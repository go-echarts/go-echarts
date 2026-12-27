{{- define "base_element" -}}
<div class="container">
    <div class="item" id="{{ .ChartID }}" style="width:{{ .Initialization.Width }};height:{{ .Initialization.Height }};"></div>
</div>
{{- end -}}

{{- define "base_script" -}}
{{- $instance := chartVariable "goecharts_" .ChartID | safeJS -}}
{{- $option := chartVariable "option_" .ChartID | safeJS -}}
<script type="text/javascript">
    "use strict";
    let {{ $instance }} = echarts.init(document.getElementById('{{ .ChartID }}'), "{{ .Theme }}", { renderer: "{{  .Initialization.Renderer }}" });
    let {{ $option }} = {{ template "base_option" . }}
    {{ $instance }}.setOption({{ $option }});

  {{- range  $listener := .EventListeners }}
    {{if .Query  }}
    {{ $instance }}.on({{ $listener.EventName }}, {{ $listener.Query | safeJS }}, {{ injectInstance $listener.Handler "%MY_ECHARTS%"  $.ChartID | safeJS }});
    {{ else }}
    {{ $instance }}.on({{ $listener.EventName }}, {{ injectInstance $listener.Handler "%MY_ECHARTS%"  $.ChartID | safeJS }})
    {{ end }}
  {{- end }}

    {{- range .JSFunctions.Fns }}
    {{ injectInstance . "%MY_ECHARTS%"  $.ChartID  | safeJS }}
    {{- end }}
</script>
{{- end -}}

{{- define "base_option" }}
    {{- .JSONNotEscaped | safeJS }}
{{- end }};

{{- define "base" }}
    {{- template "base_element" . }}
    {{- template "base_script" . }}
{{- end }}
