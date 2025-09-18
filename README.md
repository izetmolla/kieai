# Kie.ai Go SDK

A comprehensive Go library for integrating with the [Kie.ai API](https://docs.kie.ai/), providing access to advanced AI capabilities including video generation, music creation, image processing, and more.

## Features

- 🎬 **Video Generation**: Veo3, Runway, Luma APIs
- 🎵 **Music Generation**: Suno API with advanced audio capabilities
- 🖼️ **Image Generation**: 4O Image, Flux Kontext, Midjourney, Nano Banana APIs
- 🍌 **Nano Banana**: Hyper-realistic, physics-aware image generation and editing
- 📁 **File Management**: Upload, download, and manage files
- 🔧 **Utility APIs**: Account management, usage tracking, system info
- ✅ **Comprehensive Error Handling**: Validation, API errors, rate limiting
- 🚀 **Easy Integration**: Simple, intuitive API design

## Installation

```bash
go get github.com/izetmolla/kieai
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "os"
    
    "github.com/izetmolla/kieai"
)

func main() {
    // Initialize client with your API key
    client := kieai.NewClient(os.Getenv("KIEAI_API_KEY"))
    
    // Generate a video
    videoReq := &kieai.Veo3GenerateRequest{
        Prompt:     "A beautiful sunset over mountains",
        Duration:   10,
        Resolution: kieai.Resolution1080P,
        Quality:    kieai.QualityQuality,
    }
    
    videoResp, err := client.GenerateVeo3Video(videoReq)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Video generation started! ID: %s\n", videoResp.ID)
    
    // Generate a hyper-realistic image with Nano Banana
    imageReq := &kieai.NanoBananaGenerateRequest{
        Prompt:       "A cyberpunk cityscape with neon lights",
        OutputFormat: kieai.FormatPNG,
        ImageSize:    kieai.NanoBananaSizeLandscape16_9,
        Resolution:   kieai.NanoBananaResolutionHD,
    }
    
    imageResp, err := client.GenerateNanoBananaImage(imageReq)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Image generation started! ID: %s\n", imageResp.ID)
}
```

## API Reference

### Video Generation

#### Veo3 API
```go
// Generate video
req := &kieai.Veo3GenerateRequest{
    Prompt:     "Your video description",
    Duration:   10,           // seconds
    Resolution: "1080p",      // 720p, 1080p, 1440p, 4k
    Quality:    "quality",    // fast, quality
    Style:      "cinematic",
    CallbackURL: "https://your-webhook.com/callback",
}

resp, err := client.GenerateVeo3Video(req)

// Get video details
details, err := client.GetVeo3VideoDetails(videoID)

// Get 1080p version
details, err := client.GetVeo3Video1080P(videoID)

// List videos
videos, err := client.ListVeo3Videos(10, 0) // limit, offset
```

#### Runway API
```go
// Generate video
req := &kieai.Veo3GenerateRequest{
    Prompt: "Transform this scene into a fantasy world",
    Duration: 15,
}

resp, err := client.GenerateRunwayVideo(req)

// Video-to-video with Aleph
alephReq := &kieai.RunwayAlephRequest{
    SourceVideo: "video_id_or_url",
    Prompt:      "Apply cyberpunk style",
    Strength:    0.8,
}

resp, err := client.GenerateRunwayAlephVideo(alephReq)
```

#### Luma API
```go
req := &kieai.Veo3GenerateRequest{
    Prompt: "A magical forest with glowing creatures",
    Duration: 20,
}

resp, err := client.GenerateLumaVideo(req)
```

### Music Generation

#### Suno API
```go
// Generate music
req := &kieai.SunoGenerateRequest{
    Prompt:   "An upbeat electronic dance track",
    Duration: 30,           // seconds
    Style:    "electronic", // genre
    Mood:     "energetic",  // mood
    Language: "en",         // language code
    Lyrics:   "Custom lyrics here",
}

resp, err := client.GenerateSunoMusic(req)

// Extend existing track
extendReq := &kieai.SunoExtendRequest{
    MusicID:  "music_id",
    Duration: 30, // additional seconds
}

resp, err := client.ExtendSunoMusic(extendReq)

// Create remix
remixReq := &kieai.SunoRemixRequest{
    MusicID: "music_id",
    Prompt:  "Make it more orchestral",
    Style:   "orchestral",
}

resp, err := client.RemixSunoMusic(remixReq)
```

### Image Generation

#### 4O Image API
```go
req := &kieai.ImageGenerateRequest{
    Prompt:  "A futuristic cityscape at night",
    Width:   1024,
    Height:  1024,
    Quality: "hd",     // standard, hd
    Format:  "png",    // png, jpg, webp
}

resp, err := client.Generate4OImage(req)

// Edit existing image
editReq := &kieai.ImageEditRequest{
    ImageID: "image_id",
    Prompt:  "Add rain effects",
    Strength: 0.7,
}

resp, err := client.Edit4OImage(editReq)
```

#### Flux Kontext API
```go
req := &kieai.FluxKontextRequest{
    ImageGenerateRequest: kieai.ImageGenerateRequest{
        Prompt: "Transform into watercolor style",
        Width:  1024,
        Height: 1024,
    },
    ContextImage: "base64_encoded_image",
    Strength:     0.8,
}

resp, err := client.GenerateFluxKontextImage(req)

// Upscale image
upscaleReq := &kieai.ImageUpscaleRequest{
    ImageID: "image_id",
    Scale:   4, // 2x, 4x, 8x
}

resp, err := client.UpscaleFluxKontextImage(upscaleReq)
```

#### Midjourney API
```go
req := &kieai.MidjourneyRequest{
    ImageGenerateRequest: kieai.ImageGenerateRequest{
        Prompt: "A majestic dragon --ar 16:9 --v 6",
        Width:  1920,
        Height: 1080,
    },
    Upscale:    true,
    Variations: 4,
    Chaos:      20,    // 0-100
    Stylize:    100,   // 0-1000
}

resp, err := client.GenerateMidjourneyImage(req)

// Create variations
varReq := &kieai.MidjourneyVariationsRequest{
    ImageID:    "image_id",
    Variations: 4,
}

resp, err := client.CreateMidjourneyVariations(varReq)
```

#### Nano Banana API (Gemini 2.5 Flash Image Preview)
Nano Banana is an advanced AI model excelling in natural language-driven image generation and editing. It produces hyper-realistic, physics-aware visuals with seamless style transformations.

```go
// Generate hyper-realistic image
req := &kieai.NanoBananaGenerateRequest{
    Prompt:       "A hyper-realistic portrait with physics-aware lighting",
    OutputFormat: kieai.FormatPNG,                    // PNG or JPEG
    ImageSize:    kieai.NanoBananaSizeLandscape16_9,  // Aspect ratio
    Resolution:   kieai.NanoBananaResolutionHD,        // Native or HD
}

resp, err := client.GenerateNanoBananaImage(req)

// Edit images (up to 5 images)
editReq := &kieai.NanoBananaEditRequest{
    Prompt:       "Transform into watercolor style",
    ImageURLs:    []string{"https://example.com/image1.jpg"}, // Up to 5 images
    OutputFormat: kieai.FormatPNG,
    ImageSize:    kieai.NanoBananaSizeSquare,
}

resp, err := client.EditNanoBananaImage(editReq)

// Real-world example: Transform photos into character figures
characterEditReq := &kieai.NanoBananaEditRequest{
    Prompt: "turn this photo into a character figure. Behind it, place a box with the character's image printed on it, and a computer showing the Blender modeling process on its screen. In front of the box, add a round plastic base with the character figure standing on it. set the scene indoors if possible",
    ImageURLs: []string{
        "https://file.aiquickdraw.com/custom-page/akr/section-images/1756223420389w8xa2jfe.png",
        "https://tempfile.aiquickdraw.com/kieai/file/kie-ai/1758223657108zkokiusj.png",
    },
    OutputFormat: kieai.FormatPNG,
    ImageSize:    kieai.NanoBananaSizeAuto,
}

resp, err := client.EditNanoBananaImage(characterEditReq)

// JSON format example (as used in API calls):
// {
//   "prompt": "turn this photo into a character figure. Behind it, place a box with the character's image printed on it, and a computer showing the Blender modeling process on its screen. In front of the box, add a round plastic base with the character figure standing on it. set the scene indoors if possible",
//   "image_urls": [
//     "https://file.aiquickdraw.com/custom-page/akr/section-images/1756223420389w8xa2jfe.png",
//     "https://tempfile.aiquickdraw.com/kieai/file/kie-ai/1758223657108zkokiusj.png"
//   ],
//   "output_format": "png",
//   "image_size": "auto"
// }

// Upscale image with face enhancement
upscaleReq := &kieai.NanoBananaUpscaleRequest{
    Image:       "base64_encoded_image",  // Base64 or file path
    Scale:       4,                       // Scale factor (1-8)
    FaceEnhance: true,                    // Enable GFPGAN face enhancement
}

resp, err := client.UpscaleNanoBananaImage(upscaleReq)

// Get image details
details, err := client.GetNanoBananaImageDetails(imageID)
```

**Available Image Sizes:**
- `NanoBananaSizeAuto` - Native resolution (default)
- `NanoBananaSizeSquare` - 1:1 aspect ratio
- `NanoBananaSizePortrait3_4` - 3:4 portrait
- `NanoBananaSizePortrait9_16` - 9:16 portrait
- `NanoBananaSizeLandscape4_3` - 4:3 landscape
- `NanoBananaSizeLandscape16_9` - 16:9 landscape

**Available Resolutions:**
- `NanoBananaResolutionNative` - Native resolution
- `NanoBananaResolutionHD` - HD resolution

**Key Features:**
- Hyper-realistic image generation
- Physics-aware lighting and materials
- Natural language image editing
- Advanced upscaling with face enhancement
- Support for multiple aspect ratios
- High-quality output formats

**Advanced Image Editing Capabilities:**
Nano Banana excels at complex image transformations using natural language. You can:
- Transform photos into character figures with detailed scenes
- Add contextual elements (boxes, computers, bases, etc.)
- Modify environments and settings
- Combine multiple input images
- Create detailed 3D-like scenes from 2D photos

**Example Use Cases:**
- Product photography enhancement
- Character design and modeling
- Scene composition and storytelling
- Artistic style transfers
- Professional photo editing

### File Management

```go
// Upload file
fileResp, err := client.UploadFileFromPath("path/to/file.jpg")

// Upload from bytes
data := []byte("file content")
fileResp, err := client.UploadFileFromBytes(data, "filename.txt")

// Get file info
info, err := client.GetFileInfo(fileID)

// List files
files, err := client.ListFiles(10, 0) // limit, offset

// Download file
data, err := client.DownloadFile(fileID)

// Delete file
err := client.DeleteFile(fileID)
```

### Account & System Management

```go
// Get account information
account, err := client.GetAccountInfo()

// Get system information
system, err := client.GetSystemInfo()

// Get credit balance
credits, err := client.GetCredits()

// Get usage statistics
stats, err := client.GetUsageStats("month") // day, week, month, year

// Health check
err := client.HealthCheck()

// Ping
err := client.Ping()
```

## Error Handling

The SDK provides comprehensive error handling with specific error types:

```go
resp, err := client.GenerateVeo3Video(req)
if err != nil {
    if kieai.IsValidationError(err) {
        // Handle validation errors
        fmt.Printf("Validation error: %v\n", err)
    } else if kieai.IsAPIError(err) {
        // Handle API errors
        apiErr, _ := kieai.GetAPIError(err)
        fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
    } else if kieai.IsRateLimitError(err) {
        // Handle rate limiting
        rateErr, _ := kieai.GetRateLimitError(err)
        fmt.Printf("Rate limited. Retry after %d seconds\n", rateErr.RetryAfter)
    } else {
        // Handle other errors
        fmt.Printf("Error: %v\n", err)
    }
}
```

## Configuration

### Custom Base URL
```go
client := kieai.NewClientWithBaseURL(apiKey, "https://custom-api.kie.ai")
```

### Custom HTTP Client
```go
client := kieai.NewClient(apiKey)
client.HTTPClient = &http.Client{
    Timeout: 60 * time.Second,
}
```

## Examples

See the [examples](./examples/) directory for comprehensive usage examples.

## API Documentation

For detailed API documentation, visit [https://docs.kie.ai/](https://docs.kie.ai/)

## Support

- **Email**: support@kie.ai
- **Documentation**: [https://docs.kie.ai/](https://docs.kie.ai/)
- **API Playground**: Available in the documentation

## License

This SDK is provided under the MIT License. See the LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
