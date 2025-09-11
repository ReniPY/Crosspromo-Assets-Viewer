package db

type Cluster struct {
	Platform         string `bson:"Platform" json:"Platform"`
	LocalizationCode string `bson:"LocalizationCode" json:"LocalizationCode"`
	StoreCode        string `bson:"StoreCode" json:"StoreCode"`
	AppId            string `bson:"AppId" json:"AppId"`
}

type CrosspromoFile struct {
	AdType   string `bson:"AdType" json:"AdType"`
	AdFormat string `bson:"AdFormat" json:"AdFormat"`
	FileSize int64  `bson:"FileSize" json:"FileSize"`
	Url      string `bson:"Url" json:"Url"`
}

type CrosspromoData struct {
	CrosspromoFiles []CrosspromoFile  `bson:"CrosspromoFiles" json:"CrosspromoFiles"`
	TextData        map[string]string `bson:"TextData" json:"TextData"`
	Url             string            `bson:"Url" json:"Url"`
}

type AdUnit struct {
	Network        string          `bson:"Network" json:"Network"`
	ZoneId         string          `bson:"ZoneId" json:"ZoneId"`
	CrosspromoData *CrosspromoData `bson:"CrosspromoData,omitempty" json:"CrosspromoData,omitempty"`
}

type AdWaterfall struct {
	Rewarded     []AdUnit `bson:"Rewarded" json:"Rewarded"`
	Banner       []AdUnit `bson:"Banner" json:"Banner"`
	Interstitial []AdUnit `bson:"Interstitial" json:"Interstitial"`
}

type AppDynamicData struct {
	UserId               *string     `bson:"UserId" json:"UserId"`
	AdWaterfall          AdWaterfall `bson:"AdWaterfall" json:"AdWaterfall"`
	AdPriority           string      `bson:"AdPriority" json:"AdPriority"`
	MonetizationPriority string      `bson:"MonetizationPriority" json:"MonetizationPriority"`
}

type AssetDocument struct {
	Cluster        Cluster        `bson:"Cluster" json:"Cluster"`
	AppDynamicData AppDynamicData `bson:"AppDynamicData" json:"AppDynamicData"`
}
