package kieai

// Version information
const (
	Version = "1.0.0"
	SDKName = "kieai-go-sdk"
)

// Model types for different AI services
type Model string

const (
	// Video Generation Models
	ModelVeo3        Model = "veo3"
	ModelRunway      Model = "runway"
	ModelRunwayAleph Model = "runway_aleph"
	ModelLuma        Model = "luma"

	// Audio & Music Models
	ModelSuno Model = "suno"

	// Image Generation Models
	ModelGPT4OImage  Model = "gpt4o_image"
	ModelFluxKontext Model = "flux_kontext"
	ModelMidjourney  Model = "midjourney"
	ModelNanoBanana  Model = "nano_banana"

	// Utility Models
	ModelFileUpload Model = "file_upload"
	ModelCommonAPI  Model = "common_api"
)

// Video Resolution Options
type VideoResolution string

const (
	Resolution720P  VideoResolution = "720p"
	Resolution1080P VideoResolution = "1080p"
	Resolution1440P VideoResolution = "1440p"
	Resolution4K    VideoResolution = "4k"
	Resolution8K    VideoResolution = "8k"
)

// Video Quality Options
type VideoQuality string

const (
	QualityFast     VideoQuality = "fast"
	QualityStandard VideoQuality = "standard"
	QualityHD       VideoQuality = "hd"
	QualityQuality  VideoQuality = "quality"
	QualityUltra    VideoQuality = "ultra"
)

// Video Style Options
type VideoStyle string

const (
	StyleCinematic         VideoStyle = "cinematic"
	StyleRealistic         VideoStyle = "realistic"
	StyleAnimated          VideoStyle = "animated"
	StyleArtistic          VideoStyle = "artistic"
	StyleDocumentary       VideoStyle = "documentary"
	StyleCommercial        VideoStyle = "commercial"
	StyleExperimentalVideo VideoStyle = "experimental"
	StyleVintage           VideoStyle = "vintage"
	StyleModern            VideoStyle = "modern"
	StyleFuturistic        VideoStyle = "futuristic"
)

// Music Style/Genre Options
type MusicStyle string

const (
	StyleElectronic        MusicStyle = "electronic"
	StyleRock              MusicStyle = "rock"
	StylePop               MusicStyle = "pop"
	StyleJazz              MusicStyle = "jazz"
	StyleClassical         MusicStyle = "classical"
	StyleHipHop            MusicStyle = "hip_hop"
	StyleCountry           MusicStyle = "country"
	StyleBlues             MusicStyle = "blues"
	StyleReggae            MusicStyle = "reggae"
	StyleFolk              MusicStyle = "folk"
	StyleAmbient           MusicStyle = "ambient"
	StyleOrchestral        MusicStyle = "orchestral"
	StyleChill             MusicStyle = "chill"
	StyleEnergetic         MusicStyle = "energetic"
	StyleMelodic           MusicStyle = "melodic"
	StyleExperimentalMusic MusicStyle = "experimental"
	StyleCinematicMusic    MusicStyle = "cinematic"
	StyleAcoustic          MusicStyle = "acoustic"
	StyleSynthetic         MusicStyle = "synthetic"
	StyleOrganic           MusicStyle = "organic"
)

// Music Mood Options
type MusicMood string

const (
	MoodHappy       MusicMood = "happy"
	MoodSad         MusicMood = "sad"
	MoodEnergetic   MusicMood = "energetic"
	MoodCalm        MusicMood = "calm"
	MoodMelancholic MusicMood = "melancholic"
	MoodUplifting   MusicMood = "uplifting"
	MoodDark        MusicMood = "dark"
	MoodBright      MusicMood = "bright"
	MoodIntense     MusicMood = "intense"
	MoodRelaxed     MusicMood = "relaxed"
	MoodMysterious  MusicMood = "mysterious"
	MoodRomantic    MusicMood = "romantic"
	MoodAggressive  MusicMood = "aggressive"
	MoodPeaceful    MusicMood = "peaceful"
	MoodNostalgic   MusicMood = "nostalgic"
	MoodOptimistic  MusicMood = "optimistic"
	MoodDramatic    MusicMood = "dramatic"
	MoodPlayful     MusicMood = "playful"
	MoodSerious     MusicMood = "serious"
	MoodDreamy      MusicMood = "dreamy"
)

// Music Instrument Options
type MusicInstrument string

const (
	InstrumentPiano       MusicInstrument = "piano"
	InstrumentGuitar      MusicInstrument = "guitar"
	InstrumentDrums       MusicInstrument = "drums"
	InstrumentBass        MusicInstrument = "bass"
	InstrumentViolin      MusicInstrument = "violin"
	InstrumentSaxophone   MusicInstrument = "saxophone"
	InstrumentTrumpet     MusicInstrument = "trumpet"
	InstrumentFlute       MusicInstrument = "flute"
	InstrumentSynthesizer MusicInstrument = "synthesizer"
	InstrumentVocals      MusicInstrument = "vocals"
	InstrumentOrchestra   MusicInstrument = "orchestra"
	InstrumentStrings     MusicInstrument = "strings"
	InstrumentBrass       MusicInstrument = "brass"
	InstrumentWoodwinds   MusicInstrument = "woodwinds"
	InstrumentPercussion  MusicInstrument = "percussion"
	InstrumentElectronic  MusicInstrument = "electronic"
	InstrumentAcoustic    MusicInstrument = "acoustic"
	InstrumentElectric    MusicInstrument = "electric"
	InstrumentClassical   MusicInstrument = "classical"
	InstrumentModern      MusicInstrument = "modern"
)

// Language Options
type Language string

const (
	LanguageEnglish    Language = "en"
	LanguageSpanish    Language = "es"
	LanguageFrench     Language = "fr"
	LanguageGerman     Language = "de"
	LanguageItalian    Language = "it"
	LanguagePortuguese Language = "pt"
	LanguageRussian    Language = "ru"
	LanguageChinese    Language = "zh"
	LanguageJapanese   Language = "ja"
	LanguageKorean     Language = "ko"
	LanguageArabic     Language = "ar"
	LanguageHindi      Language = "hi"
	LanguageDutch      Language = "nl"
	LanguageSwedish    Language = "sv"
	LanguageNorwegian  Language = "no"
	LanguageDanish     Language = "da"
	LanguageFinnish    Language = "fi"
	LanguagePolish     Language = "pl"
	LanguageTurkish    Language = "tr"
)

// Image Quality Options
type ImageQuality string

const (
	ImageQualityStandard ImageQuality = "standard"
	ImageQualityHD       ImageQuality = "hd"
	ImageQualityUltra    ImageQuality = "ultra"
	ImageQualityMax      ImageQuality = "max"
)

// Image Format Options
type ImageFormat string

const (
	FormatPNG  ImageFormat = "png"
	FormatJPG  ImageFormat = "jpg"
	FormatJPEG ImageFormat = "jpeg"
	FormatWEBP ImageFormat = "webp"
	FormatGIF  ImageFormat = "gif"
	FormatBMP  ImageFormat = "bmp"
	FormatTIFF ImageFormat = "tiff"
)

// Image Style Options
type ImageStyle string

const (
	ImageStyleRealistic      ImageStyle = "realistic"
	ImageStyleArtistic       ImageStyle = "artistic"
	ImageStyleCartoon        ImageStyle = "cartoon"
	ImageStyleAnime          ImageStyle = "anime"
	ImageStylePhotorealistic ImageStyle = "photorealistic"
	ImageStyleAbstract       ImageStyle = "abstract"
	ImageStyleMinimalist     ImageStyle = "minimalist"
	ImageStyleVintage        ImageStyle = "vintage"
	ImageStyleModern         ImageStyle = "modern"
	ImageStyleFuturistic     ImageStyle = "futuristic"
	ImageStyleCyberpunk      ImageStyle = "cyberpunk"
	ImageStyleSteampunk      ImageStyle = "steampunk"
	ImageStyleFantasy        ImageStyle = "fantasy"
	ImageStyleSciFi          ImageStyle = "sci_fi"
	ImageStyleHorror         ImageStyle = "horror"
	ImageStyleComic          ImageStyle = "comic"
	ImageStyleWatercolor     ImageStyle = "watercolor"
	ImageStyleOilPainting    ImageStyle = "oil_painting"
	ImageStyleSketch         ImageStyle = "sketch"
	ImageStyleDigital        ImageStyle = "digital"
)

// Midjourney Model Versions
type MidjourneyModel string

const (
	MJModelV1     MidjourneyModel = "v1"
	MJModelV2     MidjourneyModel = "v2"
	MJModelV3     MidjourneyModel = "v3"
	MJModelV4     MidjourneyModel = "v4"
	MJModelV5     MidjourneyModel = "v5"
	MJModelV6     MidjourneyModel = "v6"
	MJModelNiji   MidjourneyModel = "niji"
	MJModelNijiV5 MidjourneyModel = "niji_v5"
	MJModelNijiV6 MidjourneyModel = "niji_v6"
)

// Aspect Ratio Options
type AspectRatio string

const (
	AspectRatio1_1   AspectRatio = "1:1"   // Square
	AspectRatio4_3   AspectRatio = "4:3"   // Traditional
	AspectRatio3_2   AspectRatio = "3:2"   // Classic
	AspectRatio16_9  AspectRatio = "16:9"  // Widescreen
	AspectRatio16_10 AspectRatio = "16:10" // Widescreen
	AspectRatio21_9  AspectRatio = "21:9"  // Ultra-wide
	AspectRatio9_16  AspectRatio = "9:16"  // Portrait
	AspectRatio3_4   AspectRatio = "3:4"   // Portrait
	AspectRatio2_3   AspectRatio = "2:3"   // Portrait
)

// Upscale Scale Options
type UpscaleScale int

const (
	Upscale2X UpscaleScale = 2
	Upscale4X UpscaleScale = 4
	Upscale8X UpscaleScale = 8
)

// File Type Options
type FileType string

const (
	FileTypeImage    FileType = "image"
	FileTypeVideo    FileType = "video"
	FileTypeAudio    FileType = "audio"
	FileTypeDocument FileType = "document"
	FileTypeArchive  FileType = "archive"
	FileTypeOther    FileType = "other"
)

// Status Options
type Status string

const (
	StatusPending    Status = "pending"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
	StatusCancelled  Status = "cancelled"
	StatusQueued     Status = "queued"
	StatusReady      Status = "ready"
)

// Usage Period Options
type UsagePeriod string

const (
	PeriodDay   UsagePeriod = "day"
	PeriodWeek  UsagePeriod = "week"
	PeriodMonth UsagePeriod = "month"
	PeriodYear  UsagePeriod = "year"
	PeriodAll   UsagePeriod = "all"
)

// Nano Banana Model Types
type NanoBananaModel string

const (
	NanoBananaEdit     NanoBananaModel = "nano-banana-edit"
	NanoBananaGenerate NanoBananaModel = "nano-banana"
	NanoBananaUpscale  NanoBananaModel = "nano-banana-upscale"
)

// Nano Banana Image Size Options
type NanoBananaImageSize string

const (
	NanoBananaSizeAuto          NanoBananaImageSize = "auto"
	NanoBananaSizeSquare        NanoBananaImageSize = "1:1"
	NanoBananaSizePortrait3_4   NanoBananaImageSize = "3:4"
	NanoBananaSizePortrait9_16  NanoBananaImageSize = "9:16"
	NanoBananaSizeLandscape4_3  NanoBananaImageSize = "4:3"
	NanoBananaSizeLandscape16_9 NanoBananaImageSize = "16:9"
)

// Nano Banana Resolution Options
type NanoBananaResolution string

const (
	NanoBananaResolutionNative NanoBananaResolution = "native"
	NanoBananaResolutionHD     NanoBananaResolution = "hd"
)

// API endpoints
const (
	// Video APIs
	Veo3GenerateEndpoint     = "/v1/veo3/generate"
	Veo3VideoDetailsEndpoint = "/v1/veo3/video/%s"
	Veo3Video1080PEndpoint   = "/v1/veo3/video/%s/1080p"
	Veo3VideosListEndpoint   = "/v1/veo3/videos"
	Veo3VideoCancelEndpoint  = "/v1/veo3/video/%s/cancel"

	RunwayGenerateEndpoint     = "/v1/runway/generate"
	RunwayAlephEndpoint        = "/v1/runway/aleph"
	RunwayVideoDetailsEndpoint = "/v1/runway/video/%s"

	LumaGenerateEndpoint     = "/v1/luma/generate"
	LumaVideoDetailsEndpoint = "/v1/luma/video/%s"

	// Music APIs
	SunoGenerateEndpoint      = "/v1/suno/generate"
	SunoMusicDetailsEndpoint  = "/v1/suno/music/%s"
	SunoMusicListEndpoint     = "/v1/suno/music"
	SunoExtendEndpoint        = "/v1/suno/extend"
	SunoRemixEndpoint         = "/v1/suno/remix"
	SunoMusicCancelEndpoint   = "/v1/suno/music/%s/cancel"
	SunoMusicDownloadEndpoint = "/v1/suno/music/%s/download"

	// Image APIs
	Image4OGenerateEndpoint = "/v1/4o/image/generate"
	Image4ODetailsEndpoint  = "/v1/4o/image/%s"
	Image4OEditEndpoint     = "/v1/4o/image/edit"

	FluxKontextGenerateEndpoint = "/v1/flux/kontext/generate"
	FluxKontextDetailsEndpoint  = "/v1/flux/kontext/image/%s"
	FluxKontextUpscaleEndpoint  = "/v1/flux/kontext/upscale"

	MidjourneyGenerateEndpoint   = "/v1/midjourney/generate"
	MidjourneyDetailsEndpoint    = "/v1/midjourney/image/%s"
	MidjourneyUpscaleEndpoint    = "/v1/midjourney/upscale"
	MidjourneyVariationsEndpoint = "/v1/midjourney/variations"

	// Nano Banana APIs
	NanoBananaGenerateEndpoint = "/v1/nano-banana/generate"
	NanoBananaEditEndpoint     = "/v1/nano-banana/edit"
	NanoBananaUpscaleEndpoint  = "/v1/nano-banana/upscale"
	NanoBananaDetailsEndpoint  = "/v1/nano-banana/image/%s"

	// Common Image APIs
	ImagesListEndpoint    = "/v1/images"
	ImageDownloadEndpoint = "/v1/images/%s/download"
	ImageCancelEndpoint   = "/v1/images/%s/cancel"

	// File APIs
	FileUploadEndpoint   = "/v1/upload"
	FileDetailsEndpoint  = "/v1/files/%s"
	FilesListEndpoint    = "/v1/files"
	FileDownloadEndpoint = "/v1/files/%s/download"

	// Common APIs
	AccountEndpoint = "/v1/account"
	SystemEndpoint  = "/v1/system"
	CreditsEndpoint = "/v1/credits"
	UsageEndpoint   = "/v1/usage"
	HealthEndpoint  = "/v1/health"
	PingEndpoint    = "/v1/ping"
)

// Audio Format Options
type AudioFormat string

const (
	AudioFormatMP3  AudioFormat = "mp3"
	AudioFormatWAV  AudioFormat = "wav"
	AudioFormatFLAC AudioFormat = "flac"
	AudioFormatAAC  AudioFormat = "aac"
	AudioFormatOGG  AudioFormat = "ogg"
	AudioFormatM4A  AudioFormat = "m4a"
)

// Video Format Options
type VideoFormat string

const (
	VideoFormatMP4  VideoFormat = "mp4"
	VideoFormatAVI  VideoFormat = "avi"
	VideoFormatMOV  VideoFormat = "mov"
	VideoFormatWMV  VideoFormat = "wmv"
	VideoFormatFLV  VideoFormat = "flv"
	VideoFormatWEBM VideoFormat = "webm"
	VideoFormatMKV  VideoFormat = "mkv"
)

// Default values
const (
	DefaultTimeout         = 30    // seconds
	DefaultMaxDuration     = 300   // seconds
	DefaultMinDuration     = 1     // seconds
	DefaultMaxPromptLength = 10000 // characters
	DefaultMinPromptLength = 1     // characters
	DefaultMaxImageSize    = 4096  // pixels
	DefaultMinImageSize    = 64    // pixels
	DefaultMaxStrength     = 1.0
	DefaultMinStrength     = 0.0
	DefaultMaxChaos        = 100
	DefaultMinChaos        = 0
	DefaultMaxStylize      = 1000
	DefaultMinStylize      = 0
)

// HTTP status codes
const (
	StatusOK                  = 200
	StatusCreated             = 201
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusForbidden           = 403
	StatusNotFound            = 404
	StatusTooManyRequests     = 429
	StatusInternalServerError = 500
	StatusServiceUnavailable  = 503
)
