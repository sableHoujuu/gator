# Requirements
You must have postgres and go installed.
# Installation
Clone the source, open a terminal to the cloned source folder you downloaded, and run `go install`. This will register the program with your PATH.
# Setup
gator reads from a config file located in your home directory, for example `\home\<username>` on Ubuntu, named `.gatorconfig.json`. It will write and read from this file during runtime. Create the file with a single parameter, `db_url`. The value should be the url for the database you would like gator to read and write into.

Inside the `~\sql\schema\` file, there are migrations provided, written with use for `goose`. When run on an empty database, the migrations will place it in a state where it can be used with `gator`.
# Usage
After creating and setting up the config file, you can run the program with `gator` from any command line. `gator register` will create a new user with the specified username, and automatically log them in. In `gator`, users add feeds, and each user can follow feeds individually.

You can use `gator addfeed` to add a feed to the list of feeds, and `gator follow` to follow a feed. Afterwards, run `gator agg` to start an aggregation loop. In a different terminal window, you can then run `gator browse` to fetch posts from the database for your followed feeds. For a full list of commands, refer to the start of `main()` in `~\main.go`.
