# zxcvbn

A low-resource password strength estimator maintained for [Paw](https://paw.pm). It has no runtime dependencies outside the Go standard library and uses the original zxcvbn scoring model, not the current upstream JavaScript implementation.

This fork is based on [nbutton23/zxcvbn-go](https://github.com/nbutton23/zxcvbn-go), a Go port of Dropbox's [zxcvbn](https://github.com/dropbox/zxcvbn). It keeps the original dictionaries and matchers while focusing the API on the score Paw needs.

Passwords are processed as UTF-8 code points without normalization, so combining sequences count as multiple code points. This changes indexing and length handling, not the original entropy model or character-set cardinalities. Dictionary and keyboard matching use the bundled data and layouts; date and leetspeak matching retain their existing ASCII patterns.

Dictionary and leetspeak matching share one sorted dictionary index. Both narrow the candidate range as they check each character, and dictionary matching stops when no words share the current prefix. Leetspeak matching adds substitution entropy and keeps the lowest-entropy match for each interval. Substitutions remain limited to the bundled table.

Date matching recognizes numeric dates with a two-digit year or a four-digit year from 1900 through 2099. Separated dates use `/`, `-`, `\`, `_`, `.`, or one whitespace character, with the year at either end. Unseparated dates contain 4–8 ASCII digits and use a two- or four-digit year at either end. Day and month ranges, month lengths, and leap years are validated. When either day/month field exceeds 12, the matcher can infer reversed order; if both are 12 or less, it cannot resolve the intended order. Other year ranges, non-ASCII digits, and multi-character separators are not supported.

## Use

Install the module:

```sh
go get go.lucor.dev/zxcvbn
```

Estimate a password score from 0 (weakest) to 4 (strongest):

```go
package main

import (
	"fmt"
	"log"

	"go.lucor.dev/zxcvbn"
)

func main() {
	score, err := zxcvbn.Estimate("correcthorsebatterystaple")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(score)
}
```

The API is intentionally focused on the score Paw uses. It does not accept custom dictionaries or matcher filters and does not return entropy, match details, or crack-time estimates.

`Estimate` accepts valid UTF-8 passwords up to 256 Unicode code points and returns an error for invalid UTF-8 or longer input. It does not truncate passwords. An empty password returns score 0 without loading the dictionaries.

## Development

Routine tasks use [mise](https://mise.jdx.dev):

```sh
mise run setup   # download module dependencies
mise run fmt     # format source files
mise run lint    # go vet and staticcheck
mise run vuln    # check dependencies for known vulnerabilities
mise run test    # run tests
mise run check   # format check, lint, and tests
mise run fuzz    # run native Go fuzzing for 60 seconds
```

## License

MIT. See [LICENSE.txt](LICENSE.txt) for the license and copyright notices.

## Credits

Thanks to Dan Wheeler (<https://github.com/lowe>) for the original CoffeeScript implementation and its acknowledgements.

Many thanks to Mark Burnett for his 10k top passwords list (<https://xato.net/passwords/more-top-worst-passwords>) and his 2006 book, *Perfect Passwords: Selection, Protection, Authentication*.

Thanks to Wiktionary contributors for the English frequency list (<https://en.wiktionary.org/wiki/Wiktionary:Frequency_lists>), and to Randall Munroe for [xkcd](https://xkcd.com/936/).

The original implementations and background are available from [Dropbox's zxcvbn project](https://github.com/dropbox/zxcvbn), the [Python port](https://github.com/dropbox/python-zxcvbn), and [Dan Wheeler's CoffeeScript source](https://github.com/lowe/zxcvbn).
