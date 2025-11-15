<p align=center>
  <img src="https://user-images.githubusercontent.com/27065646/53551960-ae4dff80-3b3a-11e9-9075-cef786c69364.png"/>
<br>
<span>Find usernames across <a href="https://github.com/theyahya/sherlock/blob/master/sites.md">social networks</a>
<br>
  <img src="https://img.shields.io/badge/License-MIT-green.svg">
</span>

</p>

-------

Faster and minimal implementation of [sherlock-project/sherlock](https://github.com/sherlock-project/sherlock) written in Go.


### Installation

[Download an executable](https://github.com/mesuutt/sherlock/releases) or:

```
go get -u github.com/mesuutt/sherlock
```

#### See in action

[![See in action](https://asciinema.org/a/256939.png)](https://asciinema.org/a/256939?speed=1.5)

## Usage

To check for a username, run the following command:

```bash
sherlock <username>
```

For example:

```bash
sherlock user123
```

### Flags

- `-h`, `--help`: Show the help message.
- `-i`, `--only-found`: Print only found messages.
- `-p`, `--proxy`: Make requests over a proxy.
- `-v`, `--verbose`: Enable verbose mode for detailed error messages.
```

## TODO:

- [ ] Write tests

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## License

MIT
