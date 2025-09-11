package server

import (
	"context"
	"log"
	"net"

	"github.com/ReniPY/Crosspromo-Assets-Viewer/pkg/db"
	pb "github.com/ReniPY/Crosspromo-Assets-Viewer/pkg/grpcservice/gen"

	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
)

type AssetServer struct {
	pb.UnimplementedAssetServiceServer
	collection *mongo.Collection
}

func NewServer(collection *mongo.Collection) *AssetServer {
	return &AssetServer{collection: collection}
}

func (s *AssetServer) GetAssets(ctx context.Context, req *pb.GetAssetsRequest) (*pb.GetAssetsResponse, error) {
	assets, err := db.GetAssetViews(s.collection, req.StoreCode, req.AppId, req.Platform)
	if err != nil {
		return nil, err
	}

	resp := &pb.GetAssetsResponse{}
	for _, a := range assets {
		resp.Assets = append(resp.Assets, &pb.Asset{
			Localization: a.Localization,
			Platform:     a.Platform,
			AppId:        a.AppId,
			StoreCode:    a.StoreCode,
			Banner:       convertFiles(a.Banner),
			Interstitial: convertFiles(a.Interstitial),
			Rewarded:     convertFiles(a.Rewarded),
		})
	}
	return resp, nil
}

func convertFiles(files []db.FileView) *pb.AdUnit {
	unit := &pb.AdUnit{}
	for _, f := range files {
		unit.Files = append(unit.Files, &pb.CrosspromoFile{
			Url:      f.URL,
			AdType:   f.AdType,
			AdFormat: f.AdFormat,
			SizeMb:   f.SizeMb,
			Title:    f.Title,
		})
	}
	return unit
}

func RunGRPCServer(collection *mongo.Collection, port string) {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAssetServiceServer(grpcServer, NewServer(collection))

	log.Printf("gRPC server listening on %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
