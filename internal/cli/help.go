package cli

const version = "0.0.2"
const jqVersion = "1.8.1"

func shortHelp() string {
	return `tq - commandline JSON/TOML/YAML/CSV processor [version ` + version + `]

Usage:	tq [options] <jq filter> [file...]
	tq [options] --args <jq filter> [strings...]
	tq [options] --jsonargs <jq filter> [JSON_TEXTS...]

tq is a tool for processing JSON, TOML, YAML and CSV inputs, applying the
given jq filter to its inputs and producing the filter's results on
standard output. The filter language is jq 1.8.1.

The simplest filter is ., which copies tq's input to its output
unmodified except for formatting. For more advanced filters see
the jq(1) manpage ("man jq") and/or https://jqlang.org/.

Example:

	$ echo '{"foo": 0}' | tq .
	{
	  "foo": 0
	}

For listing the command options, use tq --help.
`
}

func longHelp() string {
	return `tq - commandline JSON/TOML/YAML/CSV processor [version ` + version + `]

Usage:	tq [options] <jq filter> [file...]
	tq [options] --args <jq filter> [strings...]
	tq [options] --jsonargs <jq filter> [JSON_TEXTS...]

tq is a tool for processing JSON, TOML, YAML and CSV inputs, applying the
given jq filter to its inputs and producing the filter's results on
standard output. The filter language is fully compatible with jq 1.8.1.

The simplest filter is ., which copies tq's input to its output
unmodified except for formatting. For more advanced filters see
the jq(1) manpage ("man jq") and/or https://jqlang.org/.

Example:

	$ echo '{"foo": 0}' | tq .
	{
	  "foo": 0
	}

Command options:
  -n, --null-input          use ` + "`null`" + ` as the single input value;
  -R, --raw-input           read each line as string instead of JSON;
  -s, --slurp               read all inputs into an array and use it as
                            the single input value;
  -c, --compact-output      compact instead of pretty-printed output;
  -r, --raw-output          output strings without escapes and quotes;
      --raw-output0         implies -r and output NUL after each output;
  -j, --join-output         implies -r and output without newline after
                            each output;
  -a, --ascii-output        output strings by only ASCII characters
                            using escape sequences;
  -S, --sort-keys           sort keys of each object on output;
  -C, --color-output        colorize JSON output;
  -M, --monochrome-output   disable colored output;
      --tab                 use tabs for indentation;
      --indent n            use n spaces for indentation (max 7 spaces);
      --unbuffered          flush output stream after each output;
      --stream              parse the input value in streaming fashion;
      --stream-errors       implies --stream and report parse error as
                            an array;
      --seq                 parse input/output as application/json-seq;
  -f, --from-file           load the filter from a file;
  -L, --library-path dir    search modules from the directory;
      --arg name value      set $name to the string value;
      --argjson name value  set $name to the JSON value;
      --slurpfile name file set $name to an array of JSON values read
                            from the file;
      --rawfile name file   set $name to string contents of file;
      --args                consume remaining arguments as positional
                            string values;
      --jsonargs            consume remaining arguments as positional
                            JSON values;
  -e, --exit-status         set exit status code based on the output;
  -i, --in-place            edit files in place; JSONC/TOML/YAML comments are kept;
  -b, --binary              accepted for jq compatibility;
  -V, --version             show the version;
      --build-configuration show tq's build configuration;
  -h, --help                show the help;
      --                    terminates argument processing;
      --input-format f      json, toml, yaml, csv or auto (default: auto);
      --output-format f     json, toml, yaml or csv (default: json);
      --toml-input          read input as TOML;
      --yaml-input          read input as YAML;
      --csv-input           read input as CSV;
      --toml-output         write output as TOML;
      --yaml-output         write output as YAML;
      --csv-output          write output as CSV;
      --csv-no-header       treat CSV as arrays instead of objects;
      --in-place            same as -i; rewrite files and keep JSONC/TOML/YAML comments;
                            JSON input may include JSONC comments (// and /* */);

Named arguments are also available as $ARGS.named[], while
positional arguments are available as $ARGS.positional[].
`
}
