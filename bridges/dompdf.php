use Dompdf\Dompdf;
use Dompdf\Options;

$input = json_decode(stream_get_contents(STDIN), true, 512, JSON_THROW_ON_ERROR);
$config = $input['Config'];
require $config['Autoload'];

$options = new Options;
$options->setIsRemoteEnabled($config['RemoteEnabled']);
foreach (['Chroot' => 'setChroot', 'FontDir' => 'setFontDir', 'FontCache' => 'setFontCache'] as $key => $setter) {
    if ($config[$key] !== '') {
        $options->{$setter}($config[$key]);
    }
}
$pdf = new Dompdf($options);
$request = $input['Request'];
$html = $request['html'];
$header = '<div class="pdf-header">'.$request['header_html'].'</div>';
$footer = '<div class="pdf-footer">'.$request['footer_html'].'</div>';

if (preg_match('/<body[^>]*>/i', $html)) {
    $html = preg_replace_callback('/<body[^>]*>/i', fn ($match) => $match[0].$header, $html, 1);
    $html = preg_replace_callback('/<\/body>/i', fn ($match) => $footer.$match[0], $html, 1);
} else {
    $html = $header.$html.$footer;
}

$margins = $request['options']['margins'] ?? null;
if ($margins !== null) {
    $unit = $margins['unit'];
    $html = '<style>@page { margin: '.$margins['top'].$unit.' '.$margins['right'].$unit.' '.$margins['bottom'].$unit.' '.$margins['left'].$unit.'; }</style>'.$html;
}
$pdf->loadHtml($html);
$pdf->setPaper([0, 0, $input['Width'], $input['Height']], $request['options']['orientation'] === 'landscape' ? 'landscape' : 'portrait');
$pdf->render();
echo $pdf->output();
