# Components

## Where to get components?

- shadcn-templ https://shadcn-templ.com/docs/components
- shadcn-templ used to be called templui, which we used before as our first component library (technically code distribution platform like shadcn)

## Adding a component using shadcn-templ

```sh
shadcn-templ add <component-name>
```

# Icons

## Where to get icons?

- google fonts icons: https://fonts.google.com/icons

### Adding the icon into the project

#### step 1: Edit the get_google_icons.go script

```go
var iconList = []string{
	"add",
	"home",
	"menu",
	"logout",
	"family_group",
	"check_circle",
	"schedule",
	"warning",
	// add more icons here
}
```

- choose from: https://fonts.google.com/icons

#### step 2: run the script

```sh
task get-google-icons
```

- note: the script pretty much does the "old manual way" method below

### (The old manual way) Adding the icon into the project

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

## Tool used to create the logo svg

- https://www.svgviewer.dev/
