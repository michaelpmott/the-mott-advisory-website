package server

import (
	"time"

	"github.com/michaelmott/the_mott_advisory/internal/blog"
	"github.com/michaelmott/the_mott_advisory/internal/content"
)

// The functions here describe pages to search engines as schema.org objects.
// Templates render them as JSON.

const schemaContext = "https://schema.org"

func ownerJSONLD(site content.Site) map[string]any {
	ld := map[string]any{"@type": "Person", "name": site.OwnerName, "url": site.SiteURL + "/about"}
	if site.LinkedInURL != "" {
		ld["sameAs"] = site.LinkedInURL
	}
	return ld
}

func orgJSONLD(site content.Site) map[string]any {
	return map[string]any{"@type": "Organization", "name": site.BusinessName, "url": site.SiteURL + "/"}
}

func homeJSONLD(site content.Site) []map[string]any {
	return []map[string]any{
		{
			"@context": schemaContext,
			"@type":    "WebSite",
			"name":     site.BusinessName,
			"url":      site.SiteURL + "/",
		},
		{
			"@context":    schemaContext,
			"@type":       "ProfessionalService",
			"name":        site.BusinessName,
			"url":         site.SiteURL + "/",
			"description": site.Tagline + " for mid-market companies",
			"image":       site.SiteURL + "/static/og-image.png",
			"founder":     ownerJSONLD(site),
		},
	}
}

func aboutJSONLD(site content.Site) map[string]any {
	return map[string]any{
		"@context":   schemaContext,
		"@type":      "ProfilePage",
		"url":        site.CanonicalURL,
		"mainEntity": ownerJSONLD(site),
	}
}

func serviceJSONLD(site content.Site, svc content.Service) []map[string]any {
	return []map[string]any{
		{
			"@context":    schemaContext,
			"@type":       "Service",
			"name":        svc.PageTitle,
			"description": svc.MetaDescription,
			"url":         site.CanonicalURL,
			"provider":    orgJSONLD(site),
		},
		breadcrumbJSONLD(
			crumb{"Home", site.SiteURL + "/"},
			crumb{svc.Title, site.CanonicalURL},
		),
	}
}

func postJSONLD(site content.Site, post blog.Post) []map[string]any {
	org := orgJSONLD(site)
	ld := map[string]any{
		"@context":         schemaContext,
		"@type":            "BlogPosting",
		"headline":         post.Title,
		"datePublished":    post.Created.Format(time.DateOnly),
		"dateModified":     post.Updated.Format(time.DateOnly),
		"url":              site.CanonicalURL,
		"mainEntityOfPage": site.CanonicalURL,
		"image":            site.SiteURL + "/static/og-image.png",
		"author":           ownerJSONLD(site),
		"publisher":        org,
	}
	if post.Description != "" {
		ld["description"] = post.Description
	}
	return []map[string]any{ld, breadcrumbJSONLD(
		crumb{"Home", site.SiteURL + "/"},
		crumb{"Blog", site.SiteURL + "/blog"},
		crumb{post.Title, site.CanonicalURL},
	)}
}

type crumb struct{ name, url string }

func breadcrumbJSONLD(crumbs ...crumb) map[string]any {
	items := make([]map[string]any, len(crumbs))
	for i, c := range crumbs {
		items[i] = map[string]any{"@type": "ListItem", "position": i + 1, "name": c.name, "item": c.url}
	}
	return map[string]any{"@context": schemaContext, "@type": "BreadcrumbList", "itemListElement": items}
}
