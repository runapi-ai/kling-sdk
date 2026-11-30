package kling

// TextToImageModel identifies a Kling image model.
type TextToImageModel string

const (
	ModelKlingV4Image     TextToImageModel = generatedTextToImageModelKlingV4Image
	ModelKlingV4LongImage TextToImageModel = generatedTextToImageModelKlingV4LongImage
)

type ImageElement struct {
	Name        string   `json:"name" help:"required; unique name, 1-20 Chinese characters, letters, digits or underscores"`
	ImageURLs   []string `json:"image_urls" help:"required; 2-4 image URLs"`
	Description string   `json:"description,omitempty" help:"optional; up to 100 characters"`
	Tag         string   `json:"tag,omitempty" help:"optional; character, animal, prop, costume, scene, effect or others"`
}

type TextToImageParams struct {
	Model            TextToImageModel `json:"model" help:"required; image model slug"`
	Prompt           string           `json:"prompt" help:"required; up to 20000 characters; references must name supplied images or elements"`
	Mode             string           `json:"mode,omitempty" help:"standard images only; default or series"`
	OutputCount      int              `json:"output_count,omitempty" help:"standard images only; default mode 1-9, series requires 2-10"`
	OutputResolution string           `json:"output_resolution,omitempty" help:"optional; standard 2k/4k/8k, long 1k/2k; default 2k"`
	AspectRatio      string           `json:"aspect_ratio,omitempty" help:"standard images only; auto, 9:16, 2:3, 3:4, 1:1, 4:3, 3:2, 16:9 or 21:9"`
	SourceImageURLs  []string         `json:"source_image_urls,omitempty" help:"standard references or 1-3 ecommerce product images; HTTP(S) JPG/JPEG/PNG up to 20MB each"`
	Elements         []ImageElement   `json:"elements,omitempty" help:"standard images only; source images plus elements at most 10; each element counts once"`
	Skill            string           `json:"skill,omitempty" help:"required for long images; ecommerce or webpage"`
	Length           string           `json:"length,omitempty" help:"ecommerce only; short, medium or long; default medium"`
	StyleImageURL    string           `json:"style_image_url,omitempty" help:"webpage only; style reference URL"`
	SubjectImageURL  string           `json:"subject_image_url,omitempty" help:"webpage only; subject reference URL"`
	CallbackURL      string           `json:"callback_url,omitempty" help:"optional; webhook URL"`
}

type ImageMetadata struct {
	URL string `json:"url"`
}
type TextToImageResponse struct {
	AsyncTaskResponse
	Images []ImageMetadata `json:"images,omitempty"`
}
