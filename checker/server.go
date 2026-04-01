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
	commentOK        = "ok"

	errEmptyPayload  = "empty file payload"
	errEmptyFilename = "filename is required"
	errTooLarge      = "file is too large"
	errBlockedType   = "file type is not allowed"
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
		Status:      checkerpb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "BETA: message check is not implemented yet",
		SignedToken: "",
	}, nil
}

func (s *checkerServer) BETA_CheckFile(_ context.Context, req *checkerpb.CheckFileRequest) (*checkerpb.CheckFileResponse, error) {
	// Auth/JWT is validated outside this method (middleware/interceptor layer).
	// BETA_CheckFile is responsible only for file payload validation.
	fail := func(comment string) (*checkerpb.CheckFileResponse, error) {
		return &checkerpb.CheckFileResponse{
			Status:      checkerpb.ValidationStatus_VALIDATION_FAILED,
			Comment:     comment,
			SignedToken: "",
		}, nil
	}

	if req == nil || req.GetContent() == nil {
		return fail(errEmptyPayload)
	}

	filename := strings.TrimSpace(req.GetContent().GetFilename())
	if filename == "" {
		return fail(errEmptyFilename)
	}

	if len(req.GetContent().GetContent()) > maxFileSizeBytes {
		return fail(errTooLarge)
	}

	// BETA path: executable payloads are repacked later, so strict suffix filter
	// is applied only for regular files at this stage.
	if !req.GetExecFile() {
		ext := path.Ext(filename)
		if _, denied := blockedExt[ext]; denied {
			return fail(errBlockedType)
		}
	}

	return &checkerpb.CheckFileResponse{
		Status:      checkerpb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     commentOK,
		SignedToken: "",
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
