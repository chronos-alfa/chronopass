# CHRONOPASS

Chronopass is a tool for encrypted compression/decompression of directories.

## Usage:

```sh
chronopass <command> [args...]
```

Available commands are:

- archive
- extract

Use the `-h` flag for each command to learn more about the command

### Archiving

example command:

```sh
chronopass archive -a myarchive.chpa -d my/directory/to/be/archived
```

Chronopass will ask you for a passphrase to be used for the encryption, if you want to avoid this, you can
add this information via `-pw mypassphrase`

### Extraction

```sh
chronopass extract -a myarchive.chpa -d target/directory/for/the/extraction
```

## Note

- Chronopass uses AES256 in the background for encryption and decryption.
- `ZIP` compression is used as part of the process of creating the archive.
- `Argon2` is used for key derivation

## Disclaimer

If you forget the passphrase, there is no power in the world that can get your data back! Use with caution.