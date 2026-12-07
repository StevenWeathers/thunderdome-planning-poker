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
FEATURE_PROJECT=true FEATURE_HEALTH_CHECK=true \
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
3. Delete the previous set, once nothing refers to it: `git grep <old date> ui/src`.

To retake only some scenes, give them a new date in `previewStamps` in the same file instead of changing
`previewStamp`, so that the others keep their pictures.

A new date in the names means a page cached by a browser keeps loading the pictures it was built with.
