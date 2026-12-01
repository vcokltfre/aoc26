# Advent of Code 2026

I'm sure as fuck not doing much of it, but what I will do will be a war crime.

## Author's Note

This project is made to be a funny shitpost, and in doing so relies on making some automated requests to the AoC website. It aims to cache as much as possible and should generally make few requests, but as the maintainer of AoC states, it's a hobby for them and doesn't run on a massive scalable server cluster. Please avoid running this a lot, especially if modified in a way that makes more requests.

## What the fuck is this?

In a nutshell, it takes Python source code and compiles it into a list of tokens. These tokens just so happen to be indexes into the `<main>` element of AoC website pages. When executed, it will make requests to fetch the relevant pages and use the tokens to extract the necessary information (realistically this will only happen once because the pages will be retrieved from cache afterwards, and subsequent runs will be much faster and importantly not create load for the AoC server).

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
