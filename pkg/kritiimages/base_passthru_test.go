package kritiimages

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"testing"
)

type mockImageSource struct {
	getFileFunc  func(ctx context.Context, fileName string) ([]byte, error)
	getImageFunc func(ctx context.Context, fileName string) (image.Image, string, error)
	getFileCalls int
	getImgCalls  int
}

func (m *mockImageSource) GetFile(ctx context.Context, fileName string) ([]byte, error) {
	m.getFileCalls++
	return m.getFileFunc(ctx, fileName)
}

func (m *mockImageSource) GetImage(ctx context.Context, fileName string) (image.Image, string, error) {
	m.getImgCalls++
	return m.getImageFunc(ctx, fileName)
}

func (m *mockImageSource) UploadImage(ctx context.Context, fileName string, file image.Image) error {
	return nil
}

func TestTransformPassthruBypassesDecode(t *testing.T) {
	src := &mockImageSource{
		getFileFunc: func(ctx context.Context, fileName string) ([]byte, error) {
			return []byte("<svg>ok</svg>"), nil
		},
		getImageFunc: func(ctx context.Context, fileName string) (image.Image, string, error) {
			return nil, "", fmt.Errorf("should not be called")
		},
	}

	k := New(map[string]ImageSource{"http": src}, src)
	dest := &DestinationImage{BgColor: color.Transparent}
	options := map[TransformationOption]string{Passthru: ""}

	buffer, err := k.Transform(context.Background(), "asset.svg", dest, options)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if buffer.String() != "<svg>ok</svg>" {
		t.Fatalf("unexpected output: %q", buffer.String())
	}
	if src.getFileCalls != 1 {
		t.Fatalf("expected GetFile to be called once, got %d", src.getFileCalls)
	}
	if src.getImgCalls != 0 {
		t.Fatalf("expected GetImage to not be called, got %d", src.getImgCalls)
	}
}

func TestTransformWithoutPassthruUsesImagePath(t *testing.T) {
	src := &mockImageSource{
		getFileFunc: func(ctx context.Context, fileName string) ([]byte, error) {
			return nil, fmt.Errorf("should not be called")
		},
		getImageFunc: func(ctx context.Context, fileName string) (image.Image, string, error) {
			return image.NewRGBA(image.Rect(0, 0, 2, 2)), "png", nil
		},
	}

	k := New(map[string]ImageSource{"http": src}, src)
	dest := &DestinationImage{BgColor: color.Transparent}
	options := map[TransformationOption]string{}

	_, err := k.Transform(context.Background(), "asset.png", dest, options)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if src.getImgCalls != 1 {
		t.Fatalf("expected GetImage to be called once, got %d", src.getImgCalls)
	}
	if src.getFileCalls != 0 {
		t.Fatalf("expected GetFile to not be called, got %d", src.getFileCalls)
	}
}
