package db

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Видовые (DTO) структуры для фронтенда
type FileView struct {
	URL      string  `json:"url"`
	AdType   string  `json:"adType"`
	AdFormat string  `json:"adFormat"`
	SizeMb   float64 `json:"sizeMb"`
	Title    string  `json:"title"`
}

type AssetView struct {
	Localization string     `json:"localization"`
	Platform     string     `json:"platform"`
	AppId        string     `json:"appId"`
	StoreCode    string     `json:"storeCode"`
	Banner       []FileView `json:"banner"`
	Interstitial []FileView `json:"interstitial"`
	Rewarded     []FileView `json:"rewarded"`
}

// GetAssetViews — возвращает подготовленные для таблицы записи.
// Фильтры: storeCode, appId, platform — опциональны (если пустые, не фильтруются).
func GetAssetViews(collection *mongo.Collection, storeCode, appId, platform string) ([]AssetView, error) {
	filter := bson.M{}
	if storeCode != "" {
		filter["Cluster.StoreCode"] = storeCode
	}
	if appId != "" {
		filter["Cluster.AppId"] = appId
	}
	if platform != "" {
		filter["Cluster.Platform"] = platform
	}

	ctx := context.Background()
	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var docs []AssetDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, err
	}

	var views []AssetView
	for _, d := range docs {
		v := AssetView{
			Localization: d.Cluster.LocalizationCode,
			Platform:     d.Cluster.Platform,
			AppId:        d.Cluster.AppId,
			StoreCode:    d.Cluster.StoreCode,
		}

		collect := func(units []AdUnit) []FileView {
			out := make([]FileView, 0)
			for _, u := range units {
				if u.CrosspromoData == nil {
					continue
				}
				title := ""
				if u.CrosspromoData.TextData != nil {
					if t, ok := u.CrosspromoData.TextData["Title"]; ok {
						title = t
					}
				}
				for _, f := range u.CrosspromoData.CrosspromoFiles {
					sizeMb := float64(f.FileSize) / 1024.0 / 1024.0 // bytes -> MB
					out = append(out, FileView{
						URL:      f.Url,
						AdType:   f.AdType,
						AdFormat: f.AdFormat,
						SizeMb:   sizeMb,
						Title:    title,
					})
				}
			}
			return out
		}

		v.Banner = collect(d.AppDynamicData.AdWaterfall.Banner)
		v.Interstitial = collect(d.AppDynamicData.AdWaterfall.Interstitial)
		v.Rewarded = collect(d.AppDynamicData.AdWaterfall.Rewarded)

		views = append(views, v)
	}

	return views, nil
}
