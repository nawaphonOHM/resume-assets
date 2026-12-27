package handler

func conditionalDateTests() []conditionalRequestTest {
	const lastModified = "Wed, 21 Oct 2015 07:28:00 GMT"
	return []conditionalRequestTest{
		{
			name:        "matching last modified date",
			request:     assetConditionalRequest{ifModifiedSince: []string{lastModified}},
			headers:     map[string]string{integrationHeaderLastModified: lastModified},
			notModified: true,
		},
		{
			name:        "date after last modified",
			request:     assetConditionalRequest{ifModifiedSince: []string{"Wed, 21 Oct 2015 07:28:01 GMT"}},
			headers:     map[string]string{integrationHeaderLastModified: lastModified},
			notModified: true,
		},
		{
			name:        "date before last modified by one second",
			request:     assetConditionalRequest{ifModifiedSince: []string{"Wed, 21 Oct 2015 07:27:59 GMT"}},
			headers:     map[string]string{integrationHeaderLastModified: lastModified},
			notModified: false,
		},
		{
			name:        "invalid date",
			request:     assetConditionalRequest{ifModifiedSince: []string{"not a date"}},
			headers:     map[string]string{integrationHeaderLastModified: lastModified},
			notModified: false,
		},
		{
			name:        "legacy non HTTP last modified",
			request:     assetConditionalRequest{ifModifiedSince: []string{lastModified}},
			headers:     map[string]string{integrationHeaderLastModified: "2015-10-21T07:28:00Z"},
			notModified: false,
		},
		{
			name: "invalid if none match takes precedence",
			request: assetConditionalRequest{
				ifNoneMatch:        []string{"revision"},
				ifNoneMatchPresent: true,
				ifModifiedSince:    []string{lastModified},
			},
			headers: map[string]string{
				handlerETagHeader: conditionalRevision, integrationHeaderLastModified: lastModified,
			},
			notModified: false,
		},
		{
			name: "empty if none match takes precedence",
			request: assetConditionalRequest{
				ifNoneMatch:        []string{""},
				ifNoneMatchPresent: true,
				ifModifiedSince:    []string{lastModified},
			},
			headers:     map[string]string{integrationHeaderLastModified: lastModified},
			notModified: false,
		},
		{
			name:    "missing validators",
			request: assetConditionalRequest{},
			headers: map[string]string{
				handlerETagHeader: conditionalRevision, integrationHeaderLastModified: lastModified,
			},
			notModified: false,
		},
		{
			name: "multiple if modified since values are ignored",
			request: assetConditionalRequest{
				ifModifiedSince: []string{lastModified, lastModified},
			},
			headers:     map[string]string{integrationHeaderLastModified: lastModified},
			notModified: false,
		},
	}
}
