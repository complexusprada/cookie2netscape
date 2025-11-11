# cookie2netscape

A CLI tool to convert custom cookie format to Netscape cookie format.

## Usage

```bash
# Build the tool
go build -o cookie2netscape

# Convert cookies
./cookie2netscape -i cookies.txt -o cookies_netscape.txt
```

## Options

- `-i` - Input file path (default: cookies.txt)
- `-o` - Output file path (default: cookies_netscape.txt)

## Input Format

Tab-separated values with columns:
1. Cookie name
2. Cookie value
3. Domain
4. Path
5. Expiry date (ISO 8601 format or "Session")
6-N. Additional metadata fields

## Output Format

Netscape HTTP Cookie File format:
```
domain	flag	path	secure	expiration	name	value
```

Where:
- `domain` - The domain that can read the cookie
- `flag` - TRUE if domain starts with ".", FALSE otherwise
- `path` - The path for which the cookie is valid
- `secure` - TRUE if secure connection required, FALSE otherwise
- `expiration` - Unix timestamp (0 for session cookies)
- `name` - Cookie name
- `value` - Cookie value
