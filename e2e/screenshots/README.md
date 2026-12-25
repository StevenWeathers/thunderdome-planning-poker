# Landing page screenshots

The product pictures on the landing pages (`ui/public/img/previews`) are captured by
[landing.capture.ts](landing.capture.ts) rather than taken by hand. It seeds a demo team, signs six people in, runs
each scene through the real app and saves every picture in light and dark themes. Retake them whenever the screens
they show change.

These scripts are not part of the test suite and CI does not run them.

## Run a throwaway instance

Capture against its own database, not one you use. The demo people (`@demo.thunderdome.example`) and the team
"Phoenix Squad" are deleted and created again on each run.

```bash
docker compose up -d db
docker compose exec db createdb -U thor thunderdome_screenshots
task build
```

Then serve the build with every feature on, subscriptions off (so no plan notes appear) and generated avatars:

```bash
PORT=8090 DB_HOST=localhost DB_NAME=thunderdome_screenshots \
APP_DOMAIN=localhost COOKIE_SECURE=false HTTP_SECURE_PROTOCOL=false SMTP_ENABLED=false \
CONFIG_SUBSCRIPTIONS_ENABLED=false CONFIG_SHOW_ACTIVE_COUNTRIES=false CONFIG_AVATAR_SERVICE=goadorable \
./thunderdome-planning-poker serve
```

## Capture

```bash
cd e2e
E2E_PORT=8090 DB_NAME=thunderdome_screenshots npm run screenshots
```

Add `-- -g "story mapping"` to retake one scene. Each file is named `<scene>_<date>_<theme>.png`, with today's date
unless `SCREENSHOT_DATE` is set.

## Use the new set

1. Set `previewStamp` in `ui/src/components/landing/previews.ts` to the date in the new file names.
2. Look at every landing page in both themes.
3. Update the pictures named in the repository [README](../../README.md), which link to the files by date.
4. Delete the previous set, once nothing refers to it: `git grep <old date> -- ui/src README.md`.

To retake only some scenes, give them a new date in `previewStamps` in the same file instead of changing
`previewStamp`, so that the others keep their pictures.

A new date in the names means a page cached by a browser keeps loading the pictures it was built with.

## Retro trends

The `retro trends` scene needs a history, so it inserts seven finished retros for the demo team straight into the
database, two weeks apart, with feedback, tags, ROTI scores and action items. It runs after `retrospectives`, whose
retro is the latest point on the charts. Run `retrospectives` and `retro trends` together when retaking either.

## Teams and organizations pictures

[teams.capture.ts](teams.capture.ts) takes the pictures of the teams landing page (`team_objectives`,
`team_initiatives`, `team_services`, `team_directory`, `team_parking_lot`, `team_agreement`, `team_onboarding` and `team_availability`). It
seeds its own demo team, so it runs on its own, and `-g` retakes one scene. These features need a subscription where
the instance asks for one, so run it against the instance described above, with subscriptions off.

## Organizations pictures

[organizations.capture.ts](organizations.capture.ts) takes the pictures of the organizations landing page
(`org_chart`, `org_skills`, `org_reviews`, `org_growth`, `org_shoutouts` and `org_overview`). It makes its own
organization of the demo people, so it runs on its own with `npm run screenshots -- organizations`. The scenes build on
each other, so take them together.

## Share preview

`og_main_preview_<date>.png` is the picture link previews show for the home page, exactly 1200 by 630 and with no theme
in its name. The `share preview` scene takes it. Look at it after capturing, as the home page picks a different
headline each time.

The page's `og:image` tag in `ui/index.html` names the file, so change the date there after a retake. A new name also
makes Slack, X and search engines fetch the new picture instead of one they cached. Then delete the previous one.

## User guide pictures

[guide.capture.ts](guide.capture.ts) takes the pictures of the [user guide](../../docs/img) the same way, at 1280 by
800 in the light theme and with the app header, and writes them straight to `docs/img`. Serve the same throwaway
instance, then run it with `npm run screenshots -- guide`, or add `-g "poker game"` to retake one scene. Several scenes
use the demo team, so the first run seeds it as above.

## Agile guide pictures

[agile-guides.capture.ts](agile-guides.capture.ts) takes the pictures of the [agile guides](../../ui/src/pages/guides):
the worked example of each on the real screen, and the closer crop its tile in the index shows. Run it with
`npm run screenshots -- agile-guides`, then set their dates in `previewStamps`.

## Roadmaps, objectives, initiatives and services

The `planning` scene shoots a team roadmap and an objective with its key results (`team_roadmap`,
`team_objective_detail`). It plans over the Storefront project
that the `projects` scene makes, so run them together: `-g "projects|planning"` also retakes the Planning Poker scenes
whose names match, so delete the pictures you don't want to keep before committing.

The guide scene `projects, wiki and roadmaps` makes its own small Storefront project and writes `project-*.png` and
`roadmap.png` to `docs/img`. Retake it with `npm run screenshots -- guide -g "projects, wiki"`.

## Diagram picture

The `diagrams` scene draws in the Storefront project that the `projects` scene makes, so run them together:
`-g "projects|diagrams"`, then delete the other pictures that took.

## Admin panel pictures

[admin.capture.ts](admin.capture.ts) takes the pictures of the self-hosting page (`selfhost_admin_dashboard`,
`selfhost_system_status` and `selfhost_configuration`). It makes the first demo person an admin, so it runs on its own
with `npm run screenshots -- admin`. The configuration picture shows the settings of the instance it runs against, so
use the one described above.
