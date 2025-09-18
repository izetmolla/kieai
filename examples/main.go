package main

import (
	"fmt"
	"log"
	"os"

	"github.com/izetmolla/kieai"
)

func main() {
	// Initialize the client with your API key
	apiKey := os.Getenv("KIEAI_API_KEY")
	if apiKey == "" {
		log.Fatal("Please set KIEAI_API_KEY environment variable")
	}

	client := kieai.NewClient(apiKey)

	// Example 1: Generate a video using Veo3
	fmt.Println("=== Veo3 Video Generation Example ===")
	videoReq := &kieai.Veo3GenerateRequest{
		Prompt:     "A beautiful sunset over mountains with birds flying",
		Duration:   10,
		Resolution: kieai.Resolution1080P,
		Quality:    kieai.QualityQuality,
		Style:      kieai.StyleCinematic,
	}

	videoResp, err := client.GenerateVeo3Video(videoReq)
	if err != nil {
		log.Printf("Error generating video: %v", err)
	} else {
		fmt.Printf("Video generation started! ID: %s\n", videoResp.ID)
		fmt.Printf("Status: %s\n", videoResp.Status)
		fmt.Printf("Estimated time: %d seconds\n", videoResp.EstimatedTime)
	}

	// Example 2: Generate music using Suno
	fmt.Println("\n=== Suno Music Generation Example ===")
	musicReq := &kieai.SunoGenerateRequest{
		Prompt:   "An upbeat electronic dance track with synthesizers",
		Duration: 30,
		Style:    kieai.StyleElectronic,
		Mood:     kieai.MoodEnergetic,
	}

	musicResp, err := client.GenerateSunoMusic(musicReq)
	if err != nil {
		log.Printf("Error generating music: %v", err)
	} else {
		fmt.Printf("Music generation started! ID: %s\n", musicResp.ID)
		fmt.Printf("Status: %s\n", musicResp.Status)
	}

	// Example 3: Generate an image using 4O Image API
	fmt.Println("\n=== 4O Image Generation Example ===")
	imageReq := &kieai.ImageGenerateRequest{
		Prompt:  "A futuristic cityscape at night with neon lights",
		Width:   1024,
		Height:  1024,
		Quality: kieai.ImageQualityHD,
		Format:  kieai.FormatPNG,
	}

	imageResp, err := client.Generate4OImage(imageReq)
	if err != nil {
		log.Printf("Error generating image: %v", err)
	} else {
		fmt.Printf("Image generation started! ID: %s\n", imageResp.ID)
		fmt.Printf("Status: %s\n", imageResp.Status)
	}

	// Example 4: Generate an image using Flux Kontext
	fmt.Println("\n=== Flux Kontext Image Generation Example ===")
	fluxReq := &kieai.FluxKontextRequest{
		ImageGenerateRequest: kieai.ImageGenerateRequest{
			Prompt:  "Transform this image into a watercolor painting",
			Width:   1024,
			Height:  1024,
			Quality: kieai.ImageQualityHD,
		},
		Strength: 0.8,
	}

	fluxResp, err := client.GenerateFluxKontextImage(fluxReq)
	if err != nil {
		log.Printf("Error generating Flux image: %v", err)
	} else {
		fmt.Printf("Flux image generation started! ID: %s\n", fluxResp.ID)
		fmt.Printf("Status: %s\n", fluxResp.Status)
	}

	// Example 5: Generate an image using Midjourney
	fmt.Println("\n=== Midjourney Image Generation Example ===")
	midjourneyReq := &kieai.MidjourneyRequest{
		ImageGenerateRequest: kieai.ImageGenerateRequest{
			Prompt:  "A majestic dragon flying over a medieval castle --ar 16:9 --v 6",
			Width:   1920,
			Height:  1080,
			Quality: kieai.ImageQualityHD,
		},
		Upscale:    true,
		Variations: 4,
		Chaos:      20,
		Stylize:    100,
		Model:      kieai.MJModelV6,
	}

	midjourneyResp, err := client.GenerateMidjourneyImage(midjourneyReq)
	if err != nil {
		log.Printf("Error generating Midjourney image: %v", err)
	} else {
		fmt.Printf("Midjourney image generation started! ID: %s\n", midjourneyResp.ID)
		fmt.Printf("Status: %s\n", midjourneyResp.Status)
	}

	// Example 6: Generate an image using Nano Banana
	fmt.Println("\n=== Nano Banana Image Generation Example ===")
	nanoBananaReq := &kieai.NanoBananaGenerateRequest{
		Prompt:       "A hyper-realistic portrait of a cyberpunk character with neon lights",
		OutputFormat: kieai.FormatPNG,
		ImageSize:    kieai.NanoBananaSizeLandscape16_9,
		Resolution:   kieai.NanoBananaResolutionHD,
	}

	nanoBananaResp, err := client.GenerateNanoBananaImage(nanoBananaReq)
	if err != nil {
		log.Printf("Error generating Nano Banana image: %v", err)
	} else {
		fmt.Printf("Nano Banana image generation started! ID: %s\n", nanoBananaResp.ID)
		fmt.Printf("Status: %s\n", nanoBananaResp.Status)
	}

	// Example 7: Edit images using Nano Banana
	fmt.Println("\n=== Nano Banana Image Editing Example ===")
	nanoBananaEditReq := &kieai.NanoBananaEditRequest{
		Prompt:       "Transform this image into a watercolor painting style",
		ImageURLs:    []string{"https://example.com/image1.jpg", "https://example.com/image2.jpg"},
		OutputFormat: kieai.FormatPNG,
		ImageSize:    kieai.NanoBananaSizeSquare,
	}

	nanoBananaEditResp, err := client.EditNanoBananaImage(nanoBananaEditReq)
	if err != nil {
		log.Printf("Error editing Nano Banana image: %v", err)
	} else {
		fmt.Printf("Nano Banana image editing started! ID: %s\n", nanoBananaEditResp.ID)
		fmt.Printf("Status: %s\n", nanoBananaEditResp.Status)
	}

	// Example 7b: Real-world Nano Banana image editing example
	fmt.Println("\n=== Real-world Nano Banana Image Editing Example ===")
	realWorldEditReq := &kieai.NanoBananaEditRequest{
		Prompt: "turn this photo into a character figure. Behind it, place a box with the character's image printed on it, and a computer showing the Blender modeling process on its screen. In front of the box, add a round plastic base with the character figure standing on it. set the scene indoors if possible",
		ImageURLs: []string{
			"https://file.aiquickdraw.com/custom-page/akr/section-images/1756223420389w8xa2jfe.png",
			"https://tempfile.aiquickdraw.com/kieai/file/kie-ai/1758223657108zkokiusj.png",
		},
		OutputFormat: kieai.FormatPNG,
		ImageSize:    kieai.NanoBananaSizeAuto,
	}

	realWorldEditResp, err := client.EditNanoBananaImage(realWorldEditReq)
	if err != nil {
		log.Printf("Error editing real-world Nano Banana image: %v", err)
	} else {
		fmt.Printf("Real-world Nano Banana image editing started! ID: %s\n", realWorldEditResp.ID)
		fmt.Printf("Status: %s\n", realWorldEditResp.Status)
	}

	// Example 8: Upscale image using Nano Banana
	fmt.Println("\n=== Nano Banana Image Upscaling Example ===")
	nanoBananaUpscaleReq := &kieai.NanoBananaUpscaleRequest{
		Image:       "base64_encoded_image_or_file_path",
		Scale:       4,
		FaceEnhance: true,
	}

	nanoBananaUpscaleResp, err := client.UpscaleNanoBananaImage(nanoBananaUpscaleReq)
	if err != nil {
		log.Printf("Error upscaling Nano Banana image: %v", err)
	} else {
		fmt.Printf("Nano Banana image upscaling started! ID: %s\n", nanoBananaUpscaleResp.ID)
		fmt.Printf("Status: %s\n", nanoBananaUpscaleResp.Status)
	}

	// Example 6: Upload a file
	fmt.Println("\n=== File Upload Example ===")
	// Note: This would require an actual file to exist
	// fileResp, err := client.UploadFileFromPath("example.jpg")
	// if err != nil {
	//     log.Printf("Error uploading file: %v", err)
	// } else {
	//     fmt.Printf("File uploaded! ID: %s\n", fileResp.ID)
	//     fmt.Printf("URL: %s\n", fileResp.URL)
	// }

	// Example 7: Get account information
	fmt.Println("\n=== Account Information Example ===")
	accountInfo, err := client.GetAccountInfo()
	if err != nil {
		log.Printf("Error getting account info: %v", err)
	} else {
		fmt.Printf("Account ID: %s\n", accountInfo.ID)
		fmt.Printf("Email: %s\n", accountInfo.Email)
		fmt.Printf("Credits: %d\n", accountInfo.Credits)
		fmt.Printf("Plan: %s\n", accountInfo.Plan)
	}

	// Example 8: Get system information
	fmt.Println("\n=== System Information Example ===")
	systemInfo, err := client.GetSystemInfo()
	if err != nil {
		log.Printf("Error getting system info: %v", err)
	} else {
		fmt.Printf("System Version: %s\n", systemInfo.Version)
		fmt.Printf("Status: %s\n", systemInfo.Status)
		fmt.Printf("Maintenance Mode: %t\n", systemInfo.Maintenance)
		fmt.Printf("Uptime: %s\n", systemInfo.Uptime)
	}

	// Example 9: Error handling
	fmt.Println("\n=== Error Handling Example ===")
	invalidReq := &kieai.Veo3GenerateRequest{
		Prompt: "", // Empty prompt should cause validation error
	}

	_, err = client.GenerateVeo3Video(invalidReq)
	if err != nil {
		if kieai.IsValidationError(err) {
			fmt.Printf("Validation error: %v\n", err)
		} else if kieai.IsAPIError(err) {
			fmt.Printf("API error: %v\n", err)
		} else if kieai.IsRateLimitError(err) {
			fmt.Printf("Rate limit error: %v\n", err)
		} else {
			fmt.Printf("Other error: %v\n", err)
		}
	}

	// Example 10: Check generation status
	if videoResp != nil {
		fmt.Println("\n=== Checking Video Status ===")
		videoDetails, err := client.GetVeo3VideoDetails(videoResp.ID)
		if err != nil {
			log.Printf("Error getting video details: %v", err)
		} else {
			fmt.Printf("Video Status: %s\n", videoDetails.Status)
			if videoDetails.VideoURL != "" {
				fmt.Printf("Video URL: %s\n", videoDetails.VideoURL)
			}
			if videoDetails.ThumbnailURL != "" {
				fmt.Printf("Thumbnail URL: %s\n", videoDetails.ThumbnailURL)
			}
		}
	}

	fmt.Println("\n=== Examples completed! ===")
}
