#!/bin/sh

if ! command -v vale >/dev/null 2>&1; then
    printf '%s\n' 'Vale 3.x is unavailable. Skipping prose feedback.'
    exit 0
fi

case "$(vale --version)" in
    'vale version 3.'*) ;;
    *)
        printf '%s\n' 'Use Vale 3.x for prose feedback.'
        exit 0
        ;;
esac

vale --no-global --config=.vale.ini --no-exit README.md docs/src/content/docs ||
    printf '%s\n' 'Vale could not complete its prose check.'
