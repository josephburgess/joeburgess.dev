# [joeburgess.dev](https://joeburgess.dev)

My personal website built with Go, serving as a basic snapshot of what I'm up to. Its pretty lightweight and just shows some GitHub activity. I didn't use a frontend framework, just Go's `html/template` package.

<p align="center">
    <img src=".github/screenshot.png" width="600" />
</p>

## Features

- Dark/light theme (rose pine)
- GitHub integration — recent repos and activity
- Weather via my own [breeze API](https://github.com/josephburgess/breeze)
- Background data refresh (hourly, not on page load)
- Blog powered by [glogger](https://github.com/josephburgess/glogger)
- Responsive

## Stack

- **Backend**: Go with stdlib `net/http`
- **Templating**: Go `html/template`
- **Blog**: [glogger](https://github.com/josephburgess/glogger) — my own lightweight markdown blog engine
- **Hosting**: Docker on a DigitalOcean VPS (infra via [backstage](https://github.com/josephburgess/backstage))

## Running locally

If for some reason you wanted to run it locally:

```bash
git clone https://github.com/josephburgess/joeburgess.dev.git
cd joeburgess.dev
# optional: put BREEZE_API_KEY and the SPOTIFY_ keys in .env for the status bar
go run main.go  # or DEV_MODE=1 air for hot reload
```

## Weather

I added the weather mainly because I wanted to integrate it with [breeze](https://github.com/josephburgess/breeze), a lightweight API service I've set up for [gust](http://github.com/josephburgess/gust), another small project I'm working on. I am now based back home in London, so that's where it shows the weather for.

The weather requires a `BREEZE_API_KEY`. Without one it's simply hidden. You can get a key via [gust](https://github.com/josephburgess/gust) or use your own OpenWeatherMap key pointed at a local breeze instance.

## Spotify

The status bar shows my last played track. Without `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET` and `SPOTIFY_REFRESH_TOKEN` set it will be hidden.

To get the refresh token, create a Spotify app (dev mode needs Premium) with the redirect URI `http://127.0.0.1:8888/callback`. Then run the auth code flow once by hand with the `user-read-recently-played` scope.

## Blog

The site now includes a blog powered by [glogger](https://github.com/josephburgess/glogger), a lightweight blog engine package I built in go. It supports simple markdown content (no database), multiple themes, and simple integration with existing go sites.

## Traitors

`/traitors/` is a small role draw built for a game of Traitors with friends. Players register there and state their preference for the game. The hosts trigger a draw at `/traitors/admin/<TRAITORS_ADMIN_KEY>`. The game is saved to `data/traitors.json` (`TRAITORS_FILE`), which is a named volume in docker.

## Future Plans

I'm quite interested to see if I can find a way (that doesn't suck) to update the weather dynamically depending where I am in the world! I also have a few things I want to add to [glogger](https://github.com/josephburgess/glogger) too - you can see the vague roadmap in the project's README.

## Contact

Feel free to reach out to me at hi@joeburgess.dev or connect via the social links on the site.
