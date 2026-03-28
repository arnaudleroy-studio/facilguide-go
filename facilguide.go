// Package facilguide provides data types and utilities for the Facil Guide
// multilingual tech guide catalog.
//
// Facil Guide is a technology education platform designed for seniors and
// non-technical users, offering step-by-step guides in multiple languages.
// This library exposes the core catalog types, language routing helpers, and
// reference data used across the platform.
//
// For more information, visit https://facil.guide
//
// Available languages:
//   - English: https://facil.guide/en/
//   - Spanish: https://facil.guide/es/
//   - French: https://facil.guide/fr/
package facilguide

import (
	"fmt"
	"strings"
)

// Version is the current version of the facilguide-go library.
const Version = "0.1.0"

// BaseURL is the root URL of the Facil Guide platform.
const BaseURL = "https://facil.guide"

// Language represents a supported language on the platform.
type Language struct {
	// Code is the ISO 639-1 language code (e.g., "en", "es").
	Code string

	// Name is the English name of the language.
	Name string

	// NativeName is the language name in its own script.
	NativeName string

	// URLPrefix is the path prefix used in routing (e.g., "/en/").
	URLPrefix string
}

// SupportedLanguages lists all languages available on Facil Guide.
// Each language has its own URL prefix and fully translated content.
var SupportedLanguages = []Language{
	{Code: "en", Name: "English", NativeName: "English", URLPrefix: "/en/"},
	{Code: "es", Name: "Spanish", NativeName: "Espanol", URLPrefix: "/es/"},
	{Code: "fr", Name: "French", NativeName: "Francais", URLPrefix: "/fr/"},
	{Code: "pt", Name: "Portuguese", NativeName: "Portugues", URLPrefix: "/pt/"},
	{Code: "it", Name: "Italian", NativeName: "Italiano", URLPrefix: "/it/"},
}

// DefaultLanguage is the fallback language code used when no language is
// specified or detected.
const DefaultLanguage = "en"

// Category represents a top-level guide category in the catalog.
type Category struct {
	// ID is the unique identifier for this category.
	ID string

	// Name is the English display name.
	Name string

	// Slug is the URL-safe identifier used in routing.
	Slug string

	// Description provides a brief summary of what this category covers.
	Description string

	// GuideCount is the number of guides in this category.
	GuideCount int
}

// Guide represents a single how-to guide in the Facil catalog.
type Guide struct {
	// ID is the unique identifier for this guide.
	ID string

	// Title is the English title of the guide.
	Title string

	// Slug is the URL-safe identifier used in routing.
	Slug string

	// CategorySlug links this guide to its parent category.
	CategorySlug string

	// Difficulty indicates the skill level ("Beginner", "Intermediate", "Advanced").
	Difficulty string

	// EstimatedMinutes is the approximate time to complete the guide.
	EstimatedMinutes int

	// AvailableLanguages lists the language codes this guide is translated into.
	AvailableLanguages []string
}

// Categories is the reference dataset of guide categories on Facil Guide.
var Categories = []Category{
	{
		ID:          "smartphones",
		Name:        "Smartphones",
		Slug:        "smartphones",
		Description: "Learn to use your iPhone or Android phone with confidence. From basic calls to apps and settings.",
		GuideCount:  12,
	},
	{
		ID:          "computers",
		Name:        "Computers",
		Slug:        "computers",
		Description: "Desktop and laptop guides covering Windows, macOS, file management, and everyday tasks.",
		GuideCount:  10,
	},
	{
		ID:          "internet",
		Name:        "Internet and Email",
		Slug:        "internet-email",
		Description: "Browse the web safely, manage email, and understand online accounts.",
		GuideCount:  8,
	},
	{
		ID:          "social",
		Name:        "Social Media",
		Slug:        "social-media",
		Description: "Stay connected with family and friends through social platforms. Privacy-focused guidance.",
		GuideCount:  6,
	},
	{
		ID:          "security",
		Name:        "Online Safety",
		Slug:        "online-safety",
		Description: "Protect yourself from scams, manage passwords, and keep your devices secure.",
		GuideCount:  9,
	},
	{
		ID:          "smart-home",
		Name:        "Smart Home",
		Slug:        "smart-home",
		Description: "Set up and use smart speakers, video calls, streaming services, and connected devices.",
		GuideCount:  7,
	},
}

// LanguageURL builds a Facil Guide URL for a specific language.
//
//	facilguide.LanguageURL("en") // returns "https://facil.guide/en/"
//	facilguide.LanguageURL("es") // returns "https://facil.guide/es/"
func LanguageURL(langCode string) string {
	return fmt.Sprintf("%s/%s/", BaseURL, langCode)
}

// CategoryURL builds a full Facil Guide URL for a category in a given language.
//
//	facilguide.CategoryURL("es", "smartphones")
//	// returns "https://facil.guide/es/smartphones/"
func CategoryURL(langCode, categorySlug string) string {
	return fmt.Sprintf("%s/%s/%s/", BaseURL, langCode, categorySlug)
}

// GuideURL builds a full Facil Guide URL for a specific guide in a given language.
//
//	facilguide.GuideURL("fr", "smartphones", "how-to-make-a-call")
//	// returns "https://facil.guide/fr/smartphones/how-to-make-a-call/"
func GuideURL(langCode, categorySlug, guideSlug string) string {
	return fmt.Sprintf("%s/%s/%s/%s/", BaseURL, langCode, categorySlug, guideSlug)
}

// FindCategoryBySlug looks up a category by its URL slug. Returns a pointer
// to the Category if found, or nil if no match exists.
//
//	cat := facilguide.FindCategoryBySlug("smartphones")
//	if cat != nil {
//	    fmt.Println(cat.Name)       // Smartphones
//	    fmt.Println(cat.GuideCount) // 12
//	}
func FindCategoryBySlug(slug string) *Category {
	for i := range Categories {
		if Categories[i].Slug == slug {
			return &Categories[i]
		}
	}
	return nil
}

// IsValidLanguage checks whether a language code is supported by Facil Guide.
//
//	facilguide.IsValidLanguage("es") // true
//	facilguide.IsValidLanguage("de") // false
func IsValidLanguage(code string) bool {
	lower := strings.ToLower(code)
	for _, lang := range SupportedLanguages {
		if lang.Code == lower {
			return true
		}
	}
	return false
}

// FindLanguage returns the Language struct for a given code, or nil if not found.
//
//	lang := facilguide.FindLanguage("fr")
//	if lang != nil {
//	    fmt.Println(lang.NativeName) // Francais
//	}
func FindLanguage(code string) *Language {
	lower := strings.ToLower(code)
	for i := range SupportedLanguages {
		if SupportedLanguages[i].Code == lower {
			return &SupportedLanguages[i]
		}
	}
	return nil
}

// HreflangTags generates a slice of hreflang link attributes for a given path.
// This is useful for building the <link rel="alternate" hreflang="..."> tags
// required for multilingual SEO.
//
//	tags := facilguide.HreflangTags("smartphones/how-to-make-a-call/")
//	for _, tag := range tags {
//	    fmt.Println(tag)
//	    // https://facil.guide/en/smartphones/how-to-make-a-call/
//	    // https://facil.guide/es/smartphones/how-to-make-a-call/
//	    // ...
//	}
func HreflangTags(path string) map[string]string {
	tags := make(map[string]string, len(SupportedLanguages))
	for _, lang := range SupportedLanguages {
		tags[lang.Code] = fmt.Sprintf("%s/%s/%s", BaseURL, lang.Code, path)
	}
	return tags
}

// AllCategorySlugs returns a slice of all category slugs. Useful for generating
// sitemaps or pre-rendering routes.
//
//	slugs := facilguide.AllCategorySlugs()
//	// ["smartphones", "computers", "internet-email", "social-media", "online-safety", "smart-home"]
func AllCategorySlugs() []string {
	slugs := make([]string, len(Categories))
	for i, cat := range Categories {
		slugs[i] = cat.Slug
	}
	return slugs
}

// AllLanguageCodes returns a slice of all supported language codes.
//
//	codes := facilguide.AllLanguageCodes()
//	// ["en", "es", "fr", "pt", "it"]
func AllLanguageCodes() []string {
	codes := make([]string, len(SupportedLanguages))
	for i, lang := range SupportedLanguages {
		codes[i] = lang.Code
	}
	return codes
}
