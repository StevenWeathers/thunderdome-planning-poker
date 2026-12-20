package wikiapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// wikiEmbeds says where each embed a page holds is shown from. A link of a service that isn't allowed is left out, and
// shown as a link.
func (s *Service) wikiEmbeds(bodyHTML string) []*thunderdome.WikiEmbed {
	embeds := make([]*thunderdome.WikiEmbed, 0)
	for _, result := range s.Config.WikiEmbeds.ForBody(bodyHTML) {
		embeds = append(embeds, &thunderdome.WikiEmbed{
			Service: result.Service, Name: result.Name, URL: result.URL, EmbedURL: result.EmbedURL,
		})
	}

	return embeds
}

// handleResolveWikiEmbed says whether a link can be embedded and where it would be shown from
//
//	@Summary		Resolve a Wiki Embed
//	@Description	says whether a link is one of a service the instance allows pages to embed, and the address of the
//	@Description	service it is shown from. Only plain https links of the allowlist are, so that an arbitrary frame can't
//	@Description	be saved. A link that isn't gets a 400.
//	@Tags			wiki
//	@Produce		json
//	@Param			url	query		string	true	"the link to embed"
//	@Success		200	{object}	http.standardJsonResponse{data=thunderdome.WikiEmbed}
//	@Failure		400	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/wiki-embeds/resolve [get]
func (s *Service) handleResolveWikiEmbed() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, ok := s.Config.WikiEmbeds.Resolve(r.URL.Query().Get("url"))
		if !ok {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiEmbedUnsupported.Error()))
			return
		}

		web.Success(w, http.StatusOK, &thunderdome.WikiEmbed{
			Service: result.Service, Name: result.Name, URL: result.URL, EmbedURL: result.EmbedURL,
		}, nil)
	}
}
