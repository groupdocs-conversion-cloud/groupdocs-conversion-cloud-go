# GroupDocs.Conversion Cloud Go SDK

This repository contains GroupDocs.Conversion Cloud SDK for Go source code. This SDK has been developed to help you get started with using our document conversion REST API, allowing to seamlessly convert your documents to any format you need. With this single API, you can convert back and forth between over 50 types of documents and images, including all Microsoft Office and OpenDocument file formats, PDF documents, HTML, CAD, raster images and many more.

## Installation

The package is available at [github.com](https://github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go). You can install it with:

```shell
go get github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go@v1.26.12
```

or add the dependency to your go.mod and run `go mod tidy`:

```go
require (
    github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go v1.26.12
)
```

### Create an account
Creating an account is very simple. Go to Dashboard to create a free account.
We’re using Single Sign On across our websites, therefore, if you already have an account with our services, you can use it to also acccess the [Dashboard](https://dashboard.groupdocs.cloud).

### Create an API client app
Before you can make any requests to GroupDocs Cloud API you need to get a Client Id and a Client Secret. This will will be used to invoke GroupDocs Cloud API. You can get it by creating a new [Application](https://dashboard.groupdocs.cloud/applications).

## Convert document

```go
package main

import (
    "context"
    "fmt"
    "os"

    conversion "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go"
    "golang.org/x/oauth2/clientcredentials"
)

func main() {
    // Authenticate with the client credentials of your application, the token is requested and refreshed automatically
    conf := clientcredentials.Config{
        ClientID:     "XXXX-XXXX-XXXX-XXXX", // Your Client Id
        ClientSecret: "XXXXXXXXXXXXXXXX",    // Your Client Secret
        TokenURL:     "https://api.groupdocs.cloud/connect/token",
    }
    ctx := context.WithValue(context.Background(), conversion.ContextOAuth2, conf.TokenSource(context.Background()))

    client := conversion.NewAPIClient(conversion.NewConfiguration())

    file, err := os.Open("myFile.docx")
    if err != nil {
        fmt.Printf("Failed to open file: %v\n", err)
        return
    }

    // The converted document is returned as a temporary file
    result, _, err := client.ConvertApi.ConvertDocumentDirect(ctx, "pdf", file, nil)
    if err != nil {
        fmt.Printf("Conversion failed: %v\n", err)
        return
    }
    defer os.Remove(result.Name())
    defer result.Close()

    info, _ := result.Stat()
    fmt.Printf("Document converted successfully: %d bytes\n", info.Size())
}
```

## Convert document using cloud storage

Load and convert options are set with pointers: an option that is not set (nil) is not sent, so the service uses its
default value. The `models.PtrBool`, `models.PtrInt32`, `models.PtrFloat64` and `models.Ptr` helpers make setting options easy.

```go
package main

import (
    "context"
    "fmt"
    "os"

    conversion "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go"
    "github.com/groupdocs-conversion-cloud/groupdocs-conversion-cloud-go/models"
    "golang.org/x/oauth2/clientcredentials"
)

func main() {
    conf := clientcredentials.Config{
        ClientID:     "XXXX-XXXX-XXXX-XXXX", // Your Client Id
        ClientSecret: "XXXXXXXXXXXXXXXX",    // Your Client Secret
        TokenURL:     "https://api.groupdocs.cloud/connect/token",
    }
    ctx := context.WithValue(context.Background(), conversion.ContextOAuth2, conf.TokenSource(context.Background()))

    client := conversion.NewAPIClient(conversion.NewConfiguration())

    // Upload the file to the cloud storage
    file, err := os.Open("myFile.docx")
    if err != nil {
        fmt.Printf("Failed to open file: %v\n", err)
        return
    }
    if _, _, err = client.FileApi.UploadFile(ctx, "myFile.docx", file, nil); err != nil {
        fmt.Printf("Failed to upload file: %v\n", err)
        return
    }

    // Convert the file and save the result to the storage
    settings := models.ConvertSettings{
        FilePath:   "myFile.docx",
        Format:     "pdf",
        OutputPath: "converted",
        ConvertOptions: &models.PdfConvertOptions{
            FromPage:        models.PtrInt32(1),
            PagesCount:      models.PtrInt32(2),
            Dpi:             models.PtrInt32(300),
            CenterWindow:    models.PtrBool(true),
            CompressImages:  models.PtrBool(false),
            DisplayDocTitle: models.PtrBool(true),
            ImageQuality:    models.PtrInt32(100),
            MarginTop:       models.PtrInt32(5),
            MarginLeft:      models.PtrInt32(5),
            PdfFormat:       models.PdfFormatEnumPdfA1B,
        },
    }
    result, _, err := client.ConvertApi.ConvertDocument(ctx, settings)
    if err != nil {
        fmt.Printf("Conversion failed: %v\n", err)
        return
    }
    fmt.Printf("Document converted successfully: %s\n", result[0].Path)

    // Download the converted file
    converted, _, err := client.FileApi.DownloadFile(ctx, result[0].Path, nil)
    if err != nil {
        fmt.Printf("Failed to download file: %v\n", err)
        return
    }
    defer os.Remove(converted.Name())
    defer converted.Close()

    info, _ := converted.Stat()
    fmt.Printf("Downloaded %d bytes\n", info.Size())
}
```

## Error handling

When the service returns an error, the error message contains its description, and the error is a
`conversion.GenericSwaggerError` that provides the response body and the `models.ApiErrorResponse` model:

```go
_, _, err := client.ConvertApi.ConvertDocument(ctx, settings)
var apiErr conversion.GenericSwaggerError
if errors.As(err, &apiErr) {
    if model, ok := apiErr.Model().(models.ApiErrorResponse); ok {
        fmt.Println(model.Error_.Code, model.Error_.Message)
    }
}
```

## Running tests

Unit tests do not require a cloud connection. Integration tests in the `test` folder call the API and run when
`TEST_APP_SID` and `TEST_APP_KEY` environment variables contain your Client Id and Client Secret
(`TEST_API_BASE_URL` sets the API URL, `https://api.groupdocs.cloud` by default):

```shell
TEST_APP_SID=XXXX-XXXX-XXXX-XXXX TEST_APP_KEY=XXXXXXXXXXXXXXXX go test ./...
```

## Licensing

GroupDocs.Conversion Cloud Go SDK licensed under [MIT License](LICENSE).

## Resources

+ [**Website**](https://www.groupdocs.cloud)
+ [**Product Home**](https://products.groupdocs.cloud/conversion)
+ [**Documentation**](https://docs.groupdocs.cloud/display/conversioncloud/Home)
+ [**Free Support Forum**](https://forum.groupdocs.cloud/c/conversion)
+ [**Blog**](https://blog.groupdocs.cloud/category/conversion)

## Contact Us

Your feedback is very important to us. Please feel free to contact us using our [Support Forums](https://forum.groupdocs.cloud/c/conversion).
