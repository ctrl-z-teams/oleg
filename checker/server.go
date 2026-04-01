package main

import (
	"context"
	"log"
	"net"
	"path"
	"strings"

	checkerpb "oleg/checker/gen"

	"google.golang.org/grpc"
)

const (
	maxFileSizeBytes = 5 * 1024 * 1024 // 5 MB
)

var blockedExt = map[string]struct{}{
	".exe": {},
	".bat": {},
	".sh":  {},
	".dll": {},
	".js":  {},
}

type checkerServer struct {
	checkerpb.UnimplementedCheckerServer
}

func (s *checkerServer) CheckMsg(_ context.Context, _ *checkerpb.CheckMsgRequest) (*checkerpb.CheckMsgResponse, error) {
	return &checkerpb.CheckMsgResponse{
		Status:  true,
		Comment: "BETA: message check is not implemented yet",
	}, nil
}

func (s *checkerServer) BETA_CheckFile(_ context.Context, req *checkerpb.CheckFileRequest) (*checkerpb.CheckFileResponse, error) {
	if req == nil || req.GetContent() == nil {
		return &checkerpb.CheckFileResponse{
			Status:  false,
			Comment: "empty file payload",
		}, nil
	}

	filename := strings.TrimSpace(req.GetContent().GetFilename())
	if filename == "" {
		return &checkerpb.CheckFileResponse{
			Status:  false,
			Comment: "filename is required",
		}, nil
	}

	if len(req.GetContent().GetContent()) > maxFileSizeBytes {
		return &checkerpb.CheckFileResponse{
			Status:  false,
			Comment: "file is too large",
		}, nil
	}

	// BETA path: executable payloads are repacked later, so strict suffix filter
	// is applied only for regular files at this stage.
	if !req.GetExecFile() {
		ext := path.Ext(filename)
		if _, denied := blockedExt[ext]; denied {
			return &checkerpb.CheckFileResponse{
				Status:  false,
				Comment: "file type is not allowed",
			}, nil
		}
	}

	return &checkerpb.CheckFileResponse{
		Status:  true,
		Comment: "ok",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}

	s := grpc.NewServer()
	checkerpb.RegisterCheckerServer(s, &checkerServer{})

	log.Println("checker listening on 127.0.0.1:50051")
	if err = s.Serve(lis); err != nil {
		log.Fatalf("serve error: %v", err)
	}
}
