# Icons

## Where to get icons?

- google fonts icons: https://fonts.google.com/icons

### Adding the icon into the project

#### step 1: Extract the path element inside the svg

```html
<!-- from -->
<svg
  xmlns="http://www.w3.org/2000/svg"
  viewBox="0 0 24 24"
  height="24px"
  width="24px"
  fill="#e3e3e3"
>
  <path d="M11,13H5V11h6V5h2v6h6v2H13v6H11V13Z" />
</svg>

<!-- to  -->
<path d="M11,13H5V11h6V5h2v6h6v2H13v6H11V13Z" />
```

#### step 2: add to internalSvgData map

```go
var internalSvgData = map[string]string{
	"add": `<path d="M11,13H5V11h6V5h2v6h6v2H13v6H11V13Z"/>`,
}
```

### Edit Logo svg using this web app

- https://www.svgviewer.dev/
