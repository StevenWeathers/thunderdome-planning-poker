package retroapi

import "github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

func retroTemplateBuildFormatFromRequest(requestFormat retroTemplateFormatRequestBody) *thunderdome.RetroTemplateFormat {
	tf := &thunderdome.RetroTemplateFormat{
		Columns: make([]thunderdome.RetroTemplateFormatColumn, 0),
	}

	for _, col := range requestFormat.Columns {
		tf.Columns = append(tf.Columns, thunderdome.RetroTemplateFormatColumn{
			Name:  col.Name,
			Label: col.Label,
			Color: col.Color,
			Icon:  col.Icon,
		})
	}

	return tf
}
