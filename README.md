# facilguide-go

[![Go Reference](https://pkg.go.dev/badge/github.com/arnaudleroy-studio/facilguide-go.svg)](https://pkg.go.dev/github.com/arnaudleroy-studio/facilguide-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/arnaudleroy-studio/facilguide-go)](https://goreportcard.com/report/github.com/arnaudleroy-studio/facilguide-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Go library for the [Facil Guide](https://facil.guide) multilingual tech guide catalog. Provides data types, language routing utilities, and reference datasets for building applications that integrate with the Facil Guide platform.

## About Facil Guide

[Facil Guide](https://facil.guide) is a technology education platform designed for seniors and non-technical users. It offers step-by-step guides in multiple languages, covering smartphones, computers, internet safety, and smart home devices.

Available in 5 languages:

- [English](https://facil.guide/en/)
- [Spanish](https://facil.guide/es/)
- [French](https://facil.guide/fr/)
- [Portuguese](https://facil.guide/pt/)
- [Italian](https://facil.guide/it/)

## Installation

```bash
go get github.com/arnaudleroy-studio/facilguide-go
```

Requires Go 1.21 or later.

## Usage

### Language Routing

Build multilingual URLs and validate language codes:

```go
package main

import (
    "fmt"
    fg "github.com/arnaudleroy-studio/facilguide-go"
)

func main() {
    // Build language-specific URLs
    fmt.Println(fg.LanguageURL("en"))  // https://facil.guide/en/
    fmt.Println(fg.LanguageURL("es"))  // https://facil.guide/es/
    fmt.Println(fg.LanguageURL("fr"))  // https://facil.guide/fr/

    // Build category URLs per language
    fmt.Println(fg.CategoryURL("es", "smartphones"))
    // https://facil.guide/es/smartphones/

    // Build full guide URLs
    fmt.Println(fg.GuideURL("fr", "smartphones", "how-to-make-a-call"))
    // https://facil.guide/fr/smartphones/how-to-make-a-call/

    // Validate language codes
    fmt.Println(fg.IsValidLanguage("es")) // true
    fmt.Println(fg.IsValidLanguage("de")) // false
}
```

### Categories

Access the guide catalog structure:

```go
// Look up a category
cat := fg.FindCategoryBySlug("online-safety")
if cat != nil {
    fmt.Println(cat.Name)        // Online Safety
    fmt.Println(cat.Description) // Protect yourself from scams...
    fmt.Println(cat.GuideCount)  // 9
}

// Get all category slugs (useful for sitemaps)
slugs := fg.AllCategorySlugs()
for _, slug := range slugs {
    fmt.Printf("/%s/\n", slug)
}
```

### Multilingual SEO

Generate hreflang tags for proper multilingual indexing:

```go
tags := fg.HreflangTags("smartphones/how-to-make-a-call/")
for lang, url := range tags {
    fmt.Printf("<link rel=\"alternate\" hreflang=\"%s\" href=\"%s\" />\n", lang, url)
}
// <link rel="alternate" hreflang="en" href="https://facil.guide/en/smartphones/how-to-make-a-call/" />
// <link rel="alternate" hreflang="es" href="https://facil.guide/es/smartphones/how-to-make-a-call/" />
// ...
```

### Language Metadata

```go
lang := fg.FindLanguage("fr")
if lang != nil {
    fmt.Println(lang.Name)       // French
    fmt.Println(lang.NativeName) // Francais
    fmt.Println(lang.URLPrefix)  // /fr/
}

// List all supported language codes
codes := fg.AllLanguageCodes()
fmt.Println(codes) // [en es fr pt it]
```

## Guide Categories

| Category | Slug | Guides | Description |
|----------|------|--------|-------------|
| Smartphones | `smartphones` | 12 | iPhone and Android basics |
| Computers | `computers` | 10 | Windows, macOS, file management |
| Internet and Email | `internet-email` | 8 | Web browsing, email, accounts |
| Social Media | `social-media` | 6 | Social platforms with privacy focus |
| Online Safety | `online-safety` | 9 | Scam protection, passwords, security |
| Smart Home | `smart-home` | 7 | Smart speakers, streaming, connected devices |

## Supported Languages

| Language | Code | URL |
|----------|------|-----|
| English | `en` | [facil.guide/en/](https://facil.guide/en/) |
| Spanish | `es` | [facil.guide/es/](https://facil.guide/es/) |
| French | `fr` | [facil.guide/fr/](https://facil.guide/fr/) |
| Portuguese | `pt` | [facil.guide/pt/](https://facil.guide/pt/) |
| Italian | `it` | [facil.guide/it/](https://facil.guide/it/) |

## Function Reference

| Function | Description |
|----------|-------------|
| `LanguageURL(code)` | Build root URL for a language |
| `CategoryURL(lang, slug)` | Build category URL in a language |
| `GuideURL(lang, cat, slug)` | Build full guide URL |
| `FindCategoryBySlug(slug)` | Look up category by slug |
| `FindLanguage(code)` | Look up language metadata |
| `IsValidLanguage(code)` | Check if language code is supported |
| `HreflangTags(path)` | Generate hreflang map for SEO |
| `AllCategorySlugs()` | List all category slugs |
| `AllLanguageCodes()` | List all language codes |

## Related Resources

- [Facil Guide](https://facil.guide) - Main platform
- [English Guides](https://facil.guide/en/) - Full English catalog
- [Spanish Guides](https://facil.guide/es/) - Full Spanish catalog
- [French Guides](https://facil.guide/fr/) - Full French catalog

## License

MIT License. See [LICENSE](LICENSE) for details.
