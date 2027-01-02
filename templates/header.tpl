{{ define "header" }}
<head>
    <meta charset="utf-8">
    <title>{{ .PageTitle }}</title>
{{- range .JSAssets.Values }}
    <script src="{{ . }}"{{ block "script_attributes" $ }}{{ end }}></script>
{{- end }}
{{- range .CustomizedJSAssets.Values }}
    <script src="{{ . }}"{{ template "script_attributes" $ }}></script>
{{- end }}
{{- range .CSSAssets.Values }}
    <link href="{{ . }}" rel="stylesheet">
{{- end }}
{{- range .CustomizedCSSAssets.Values }}
    <link href="{{ . }}" rel="stylesheet">
{{- end }}
{{- range .CustomizedHeaders.Values }}
    {{ . | safeHTML }}
{{- end }}
</head>
{{ end }}
