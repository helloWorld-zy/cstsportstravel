package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEscapeComponentStrings(t *testing.T) {
	props := map[string]interface{}{
		"title":   "<script>alert('xss')</script>",
		"count":   42,
		"enabled": true,
		"nested": map[string]interface{}{
			"content": "<b>bold</b> & copy",
		},
		"items": []interface{}{
			"<img src=x>",
			map[string]interface{}{"text": "<p>text</p>"},
			[]interface{}{"<span>nested</span>"},
		},
	}

	escaped := EscapeComponentStrings(props)

	assert.Equal(t, "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;", escaped["title"])
	assert.Equal(t, 42, escaped["count"])
	assert.Equal(t, true, escaped["enabled"])

	nested, ok := escaped["nested"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "&lt;b&gt;bold&lt;/b&gt; &amp; copy", nested["content"])

	items, ok := escaped["items"].([]interface{})
	require.True(t, ok)
	assert.Equal(t, "&lt;img src=x&gt;", items[0])

	itemMap, ok := items[1].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "&lt;p&gt;text&lt;/p&gt;", itemMap["text"])

	nestedItems, ok := items[2].([]interface{})
	require.True(t, ok)
	assert.Equal(t, "&lt;span&gt;nested&lt;/span&gt;", nestedItems[0])
}

func TestEscapeComponentStrings_Nil(t *testing.T) {
	assert.Nil(t, EscapeComponentStrings(nil))
}

func TestComponentConfigArrayValueEscapesProps(t *testing.T) {
	arr := ComponentConfigArray{
		{
			Type:  ComponentTypeBanner,
			Order: 1,
			Props: map[string]interface{}{
				"title":     "<script>alert(1)</script>",
				"image_url": "https://example.com?x=<script>",
			},
		},
		{
			Type:  ComponentTypeRules,
			Order: 2,
			Props: map[string]interface{}{
				"content": "<p>Safe HTML</p>",
			},
		},
	}

	val, err := arr.Value()
	require.NoError(t, err)

	data, ok := val.([]byte)
	require.True(t, ok)

	var decoded ComponentConfigArray
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Len(t, decoded, 2)
	assert.Equal(t, "&lt;script&gt;alert(1)&lt;/script&gt;", decoded[0].Props["title"])
	assert.Equal(t, "https://example.com?x=&lt;script&gt;", decoded[0].Props["image_url"])
	assert.Equal(t, "&lt;p&gt;Safe HTML&lt;/p&gt;", decoded[1].Props["content"])
	assert.NotContains(t, string(data), "<script>")
}

func TestComponentConfigArrayScanAndValue(t *testing.T) {
	arr := ComponentConfigArray{
		{
			Type:  ComponentTypeBanner,
			Order: 1,
			Props: map[string]interface{}{"title": "Banner"},
		},
	}

	val, err := arr.Value()
	require.NoError(t, err)

	var scanned ComponentConfigArray
	require.NoError(t, scanned.Scan(val))
	require.Len(t, scanned, 1)
	assert.Equal(t, ComponentTypeBanner, scanned[0].Type)
	assert.Equal(t, 1, scanned[0].Order)
	assert.Equal(t, "Banner", scanned[0].Props["title"])
}
