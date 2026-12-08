# Wanikani to Anki Import Tool

A Go tool that fetches vocabulary data from the Wanikani API and generates Anki import files with cloze deletions and proper formatting.

## Features

- Fetches vocabulary data from Wanikani API by level
- Generates Anki-compatible CSV files with cloze deletions
- Handles Wanikani-specific vocabulary prefixes like `〜` (suffix indicator)
- Sanitizes mnemonic text by removing HTML tags and converting line breaks to `<br>` tags
- Creates separate files for each level (e.g., `output/level_1.txt`, `output/level_2.txt`)
- Uses proper Anki headers for import compatibility

## Installation

1. Ensure you have Go 1.27 or higher installed
2. Clone or download this repository
3. Run `go mod tidy` to install dependencies
4. Build the project with `go build -o wanki`

## Setup

1. Obtain a Wanikani API key from your [Wanikani account settings](https://www.wanikani.com/settings/account)
2. Create a `.env` file in the project root with your API key:
   ```
   WANIKANI_API_KEY=your_api_key_here
   ```
3. Ensure you have write permissions to the project directory

## Usage

```
./wanki <level> [level2]
```

### Examples

- Fetch only level 5: `./wanki 5`
- Fetch levels 3-5: `./wanki 3 5`
- Fetch levels 1-10: `./wanki 1 10`

The tool will create individual files in the `output/` directory:
- `output/level_5.txt` (for single level)
- `output/level_3-5.txt` (for range)

## Documentation

- [Wanikani API Documentation](https://docs.api.wanikani.com/20170710/)
- [Anki File Import Documentation](https://docs.ankiweb.net/manual/importing/text-files)

## Output Format

Generated files follow Anki's CSV import format with these columns:
1. `sort` - Unique sort key for card ordering
2. `ja` - Japanese sentence
3. `cloze` - Cloze deletion with {{c1::}} syntax
4. `ja_audio` - Japanese audio (empty in this tool)
5. `en` - English translation
6. `characters` - Vocabulary characters (with prefix if applicable)
7. `characters_primary_meaning` - Primary meaning
8. `characters_primary_reading` - Primary reading
9. `hint` - Same as primary meaning
10. `meaning_mnemonic` - Meaning mnemonic
11. `reading_mnemonic` - Reading mnemonic
12. `parts_of_speech` - Parts of speech
13. `tags` - WKID and WKLevel tags

## License

This project is licensed under the GNU General Public License v3.0. See the [LICENSE](LICENSE) file for full license text.
