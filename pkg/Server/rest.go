package server

import (
	"context"
	"encoding/json"
	"net/http"

	pb "github.com/ReniPY/Crosspromo-Assets-Viewer/pkg/grpcservice/gen"
	"google.golang.org/grpc"
)

type RestServer struct {
	GRPCAddr string
}

func NewRestServer(grpcAddr string) *RestServer {
	return &RestServer{GRPCAddr: grpcAddr}
}

func (s *RestServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	q := r.URL.Query()
	storeCode := q.Get("storeCode")
	platform := q.Get("platform")
	appId := q.Get("appId")

	conn, err := grpc.Dial(s.GRPCAddr, grpc.WithInsecure())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer conn.Close()

	client := pb.NewAssetServiceClient(conn)
	resp, err := client.GetAssets(context.Background(), &pb.GetAssetsRequest{
		StoreCode: storeCode,
		Platform:  platform,
		AppId:     appId,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// маппим для Vue
	type AssetJSON struct {
		Localization string               `json:"localization"`
		Platform     string               `json:"platform"`
		AppId        string               `json:"appId"`
		StoreCode    string               `json:"storeCode"`
		Banner       []*pb.CrosspromoFile `json:"banner"`
		Interstitial []*pb.CrosspromoFile `json:"interstitial"`
		Rewarded     []*pb.CrosspromoFile `json:"rewarded"`
	}

	assetsJSON := make([]AssetJSON, 0, len(resp.Assets))
	for _, a := range resp.Assets {
		assetsJSON = append(assetsJSON, AssetJSON{
			Localization: a.Localization,
			Platform:     a.Platform,
			AppId:        a.AppId,
			StoreCode:    a.StoreCode,
			Banner:       a.Banner.Files,
			Interstitial: a.Interstitial.Files,
			Rewarded:     a.Rewarded.Files,
		})
	}

	json.NewEncoder(w).Encode(assetsJSON)
}
