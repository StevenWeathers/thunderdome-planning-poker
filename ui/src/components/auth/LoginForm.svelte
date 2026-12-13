<script lang="ts">
  import { AppConfig, appRoutes, PathPrefix } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { Fingerprint, Lock, Mail, Shield } from '@lucide/svelte';
  import PasswordInput from '../forms/PasswordInput.svelte';
  import Google from '../icons/Google.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import OtpForm from './OtpForm.svelte';
  import ForgotPasswordForm from './ForgotPasswordForm.svelte';
  import MagicLinkForm from './MagicLinkForm.svelte';
  import UnverifiedEmailNotice from './UnverifiedEmailNotice.svelte';
  import OrgSSOLogin from './OrgSSOLogin.svelte';
  import OrgSSOLinkPass from './OrgSSOLinkPass.svelte';
  import { isSSORequired, linkPassOffered } from './orgSSO';
  import { isEmailNotVerified } from './emailVerification';
  import { startSession, toSessionUser } from './session';
  import { getPasskey, passkeyPromptDismissed, passkeysSupported } from './passkey';

  interface Props {
    registerLink?: string;
    targetPage?: any;
    router: any;
    xfetch?: ApiClient;
    notifications?: NotificationService;
  }

  let {
    registerLink = '',
    targetPage = appRoutes.landing,
    router,
    xfetch = (async () => new Response()) as ApiClient,
    notifications = {
      success: () => {},
      danger: () => {},
      warning: () => {},
      info: () => {},
      show: () => {},
      removeToast: () => {},
    } as NotificationService,
  }: Props = $props();

  const {
    LdapEnabled,
    GoogleAuthEnabled,
    HeaderAuthEnabled,
    OIDCAuthEnabled,
    OIDCProviderName,
    MagicLinkEnabled,
    MagicLinkRequired,
    PasskeyEnabled,
    OrgSSOEnabled,
  } = AppConfig;
  const orgSSOOffered = !!OrgSSOEnabled && !LdapEnabled && !HeaderAuthEnabled;
  const passkeyLoginOffered = !!PasskeyEnabled && !LdapEnabled && !HeaderAuthEnabled && passkeysSupported();
  const authEndpoint = LdapEnabled ? '/api/auth/ldap' : '/api/auth';

  let email = $state('');
  let password = $state('');
  let forgotPassword = $state(false);
  let magicLink = $state(!!MagicLinkRequired);
  // set when the server refused the sign in for want of a verified email, which they can ask to be sent again
  let emailNotVerified = $state(false);
  // set when the server refused the sign in because an organization requires its SSO for the account
  let ssoRequired = $state(false);
  // set when the password was right but its organization requires SSO, so the account can link to it instead
  let linkPass = $state<'link' | 'mfa' | ''>('');

  let mfaRequired = $state(false);
  let mfaUser: any = null;
  let mfaSessionId: string | null = null;

  function googleLogin() {
    window.location.href = `${PathPrefix}/oauth/google/login`;
  }

  function oidcLogin() {
    window.location.href = `${PathPrefix}/oauth/${OIDCProviderName.toLowerCase()}/login`;
  }

  function toggleForgotPassword() {
    forgotPassword = !forgotPassword;
  }

  function handleLoginSubmit(e: Event) {
    e.preventDefault();
    emailNotVerified = false;
    ssoRequired = false;

    const body = {
      email,
      password,
    };

    xfetch(authEndpoint, { body, skip401Redirect: true })
      .then((res: any) => res.json())
      .then(function (result: any) {
        const newUser = toSessionUser(result.data);
        if (result.data.mfaRequired) {
          mfaRequired = true;
          mfaUser = newUser;
          mfaSessionId = result.data.sessionId;
        } else {
          startSession(newUser, result.data.user.theme);
          router.route(targetPage, true);
        }
      })
      .catch(async function (error) {
        if (await isEmailNotVerified(error)) {
          emailNotVerified = true;
          return;
        }
        const offered = await linkPassOffered(error);
        if (offered !== '') {
          linkPass = offered;
          return;
        }
        if (await isSSORequired(error)) {
          ssoRequired = true;
          return;
        }
        notifications.danger($LL.authError());
      });
  }

  let passkeyBusy = $state(false);

  async function passkeyLogin() {
    if (passkeyBusy) {
      return;
    }
    passkeyBusy = true;
    emailNotVerified = false;
    ssoRequired = false;

    try {
      const begin = await xfetch('/api/auth/passkey/login/begin', { method: 'POST', skip401Redirect: true }).then(
        (res: Response) => res.json(),
      );
      const credential = await getPasskey(begin.data.options);
      const result = await xfetch('/api/auth/passkey/login/finish', {
        body: { challengeId: begin.data.challengeId, credential },
        skip401Redirect: true,
      }).then((res: Response) => res.json());

      // a passkey verifies the user itself, so there is no authenticator code to ask for
      startSession(toSessionUser(result.data), result.data.user.theme);
      router.route(targetPage, true);
    } catch (error) {
      if (await isEmailNotVerified(error)) {
        emailNotVerified = true;
      } else if (await isSSORequired(error)) {
        ssoRequired = true;
      } else if (!passkeyPromptDismissed(error)) {
        notifications.danger($LL.passkeyLoginFailed());
      }
    } finally {
      passkeyBusy = false;
    }
  }

  function authMfa(token: string) {
    const body = {
      passcode: token,
      sessionId: mfaSessionId,
    };

    xfetch('/api/auth/mfa', { body, skip401Redirect: true })
      .then((res: any) => res.json())
      .then(function () {
        user.create(mfaUser);
        router.route(targetPage, true);
      })
      .catch(function (error) {
        if (error?.[1]?.status === 429) {
          // the pending login was discarded, start over
          mfaRequired = false;
          notifications.danger($LL.mfaTooManyAttempts());
        } else {
          notifications.danger($LL.mfaAuthError());
        }
      });
  }

  function sendPasswordReset(email: string) {
    const body = {
      email,
    };

    xfetch('/api/auth/forgot-password', { body })
      .then(function () {
        notifications.success(
          $LL.sendResetPasswordSuccess({
            email,
          }),
          2000,
        );
        forgotPassword = !forgotPassword;
      })
      .catch(function () {
        notifications.danger($LL.sendResetPasswordError());
      });
  }
</script>

{#if OIDCAuthEnabled}
  <button
    onclick={oidcLogin}
    data-testid="login"
    class="w-full group relative flex justify-center py-3 px-4 border border-transparent text-lg font-medium rounded-lg text-white transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 bg-gradient-to-r from-purple-500 to-indigo-500 hover:from-purple-600 hover:to-indigo-600 disabled:opacity-50 disabled:cursor-not-allowed"
  >
    <span class="flex items-center pe-3">
      <Lock class="h-5 w-5 text-purple-300 group-hover:text-purple-200" aria-hidden="true" />
    </span>
    {$LL.loginWithSSO({ provider: OIDCProviderName })}
  </button>
{/if}

{#if linkPass !== ''}
  <OrgSSOLinkPass
    {xfetch}
    {notifications}
    mfaRequired={linkPass === 'mfa'}
    onDone={() => {
      linkPass = '';
      password = '';
    }}
  />
{/if}

{#if !OIDCAuthEnabled && !forgotPassword && !mfaRequired && linkPass === ''}
  {#if emailNotVerified}
    <UnverifiedEmailNotice {xfetch} {notifications} initialEmail={email} />
  {/if}
  {#if magicLink}
    <MagicLinkForm
      {xfetch}
      {notifications}
      {targetPage}
      initialEmail={email}
      onReturn={MagicLinkRequired ? undefined : () => (magicLink = false)}
    />
  {:else}
    <form onsubmit={handleLoginSubmit} class="space-y-6" name="login" id="login">
      <TextInput
        id="email"
        data-testid="username"
        placeholder={$LL.enterYourEmail()}
        required
        bind:value={email}
        icon={Mail}
        autocomplete="email"
      />

      <PasswordInput
        bind:value={password}
        placeholder={$LL.yourPasswordPlaceholder()}
        id="password"
        name="password"
        data-testid="password"
        required
      />

      {#if !LdapEnabled}
        <div class="flex items-center justify-end text-sm">
          <a
            class="font-medium text-purple-600 dark:text-purple-400 hover:text-purple-500 dark:hover:text-purple-300 transition-all duration-300 cursor-pointer"
            onclick={e => {
              e.preventDefault();
              toggleForgotPassword();
            }}
            href={appRoutes.login}
          >
            {$LL.forgotPassword()}
          </a>
        </div>
      {/if}

      <button
        data-testid="login"
        type="submit"
        class="w-full group relative flex justify-center py-3 px-4 border border-transparent text-lg font-medium rounded-lg text-white transition-all duration-300 transform hover:scale-105 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-purple-500 bg-gradient-to-r from-purple-500 to-indigo-500 hover:from-purple-600 hover:to-indigo-600 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <span class="absolute left-0 inset-y-0 flex items-center ps-3">
          <Lock class="h-5 w-5 text-purple-300 group-hover:text-purple-200" aria-hidden="true" />
        </span>
        {$LL.login()}
      </button>
    </form>
    {#if MagicLinkEnabled}
      <button
        type="button"
        data-testid="use-magic-link"
        class="w-full flex justify-center items-center gap-2 mt-4 py-3 px-4 rounded-lg border border-purple-500 font-medium text-purple-600 dark:text-purple-300 hover:bg-purple-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-purple-500"
        onclick={() => (magicLink = true)}
      >
        <Mail class="h-5 w-5" aria-hidden="true" />
        {$LL.magicLinkSend()}
      </button>
    {/if}
  {/if}
  {#if passkeyLoginOffered}
    <button
      type="button"
      data-testid="use-passkey"
      disabled={passkeyBusy}
      class="w-full flex justify-center items-center gap-2 mt-4 py-3 px-4 rounded-lg border border-purple-500 font-medium text-purple-600 dark:text-purple-300 hover:bg-purple-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-purple-500 disabled:opacity-50 disabled:cursor-not-allowed"
      onclick={passkeyLogin}
    >
      <Fingerprint class="h-5 w-5" aria-hidden="true" />
      {$LL.passkeyLogin()}
    </button>
  {/if}
  {#if orgSSOOffered}
    <OrgSSOLogin {xfetch} {notifications} initialEmail={email} required={ssoRequired} />
  {/if}
  {#if GoogleAuthEnabled && !HeaderAuthEnabled && !LdapEnabled}
    <div class="w-full space-y-4 mt-4">
      <div class="flex items-center space-x-2">
        <div class="flex-grow h-px bg-gray-300"></div>
        <span class="uppercase text-sm text-gray-500 dark:text-gray-400 font-medium">Or continue with</span>
        <div class="flex-grow h-px bg-gray-300"></div>
      </div>
      <button
        onclick={googleLogin}
        class="inline-flex w-full items-center justify-center rounded-md border border-gray-600 dark:border-gray-400 hover:border-indigo-600 dark:hover:border-purple-400 px-4 py-2 shadow-sm disabled:cursor-wait disabled:opacity-50"
      >
        <span class="sr-only">Sign in with Google</span>
        <Google class="w-8 h-8" />
      </button>
    </div>
  {/if}
  {#if registerLink !== ''}
    <div class="m-auto mt-6 w-fit md:mt-8">
      <span class="m-auto dark:text-gray-400"
        >{$LL.createAccountTagline()}
        <a class="font-semibold text-indigo-600 dark:text-indigo-100" href={registerLink}>{$LL.createAccount()}</a>
      </span>
    </div>
  {/if}
{/if}

{#if forgotPassword}
  <ForgotPasswordForm onSubmit={sendPasswordReset} {toggleForgotPassword} />
{/if}

{#if mfaRequired}
  <OtpForm {authMfa} />
{/if}
