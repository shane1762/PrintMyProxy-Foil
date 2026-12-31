$ErrorActionPreference='Stop'
function KeyOf($value) {
  return (($value -split ':')[-1] -replace '[^a-zA-Z0-9]','').ToLowerInvariant()
}
function Caption($node) {
  $v=$node.SelectSingleNode("./*[local-name()='Property' and substring-after(@name,':')='DisplayName']/*[local-name()='Value']")
  if($v){return $v.InnerText}
  return ''
}
function Inspect-Ticket($caps,$doc,$recipe,$edit) {
  $result=[ordered]@{}
  $modified=$false
  $list=@()
  foreach($f in $caps.SelectNodes("/*/*[local-name()='Feature']")){
    $id=$f.GetAttribute('name')
    $key=KeyOf $id
    $title=KeyOf (Caption $f)
    if($list.Count -lt 100){$list+=($id -replace '[^a-zA-Z0-9_.:-]','')}
    $kind=''
    if($key -match '^(page|job|document)?(epson|ep)?(colorcontrols|colormode|colormanagementmode|coloradjustmentmode|colorcorrectionmode)$' -or $title -eq 'colormode'){$kind='Color'}
    if($key -match '^(page|job|document)?(epson|ep)?thickpaper(andenvelopes?)?(mode)?$' -or $title -in @('thickpaper','thickpaperandenvelopes')){$kind='Thick'}
    if(!$kind){continue}
    $targets=if($kind -eq 'Color'){
      if($recipe -eq 'blue'){'^(epsonstandard|epsonstandardsrgb)$'}else{'^epsonvivid$'}
    }elseif($recipe -eq 'blue'){'^(on|true|enabled|enable|thickpaperon)$'}else{'^(off|false|disabled|disable|thickpaperoff)$'}
    $options=@($f.SelectNodes("./*[local-name()='Option']")|Where-Object {
      (KeyOf $_.GetAttribute('name')) -match $targets -or (KeyOf (Caption $_)) -match $targets
    })
    if($options.Count -ne 1){continue}
    $feature=@($doc.SelectNodes("/*/*[local-name()='Feature']")|Where-Object {$_.GetAttribute('name') -ceq $id})
    if($feature.Count -ne 1){continue}
    $existing=@($feature[0].SelectNodes("./*[local-name()='Option']"))
    if($existing.Count -ne 1){continue}
    $opt=$options[0].GetAttribute('name')
    if(!$opt){continue}
    if($opt.Contains(':')){
      $prefix=$opt.Split(':')[0]
      if(!$options[0].GetNamespaceOfPrefix($prefix) -or $options[0].GetNamespaceOfPrefix($prefix) -cne $existing[0].GetNamespaceOfPrefix($prefix)){continue}
    }
    if($result.Contains($kind)){throw 'Ambiguous driver options'}
    $match=$existing[0].GetAttribute('name') -ceq $opt
    $result[$kind]=if($match){'matched'}else{'different'}
    if($edit -and !$match -and !$existing[0].HasChildNodes -and $options[0].GetAttribute('constrained') -notmatch 'DeviceSettings|PrintTicket|AdminSettings'){
      $existing[0].SetAttribute('name',$opt)
      $modified=$true
    }
  }
  $result.Features=$list
  $result.Modified=$modified
  return $result
}
function Read-XmlStream($stream){
 $xml=[xml]::new()
 $xml.XmlResolver=$null
 $stream.Position=0
 $xml.Load($stream)
 return $xml
}
function Run-Ticket($req){
 Add-Type -AssemblyName ReachFramework
 Add-Type -AssemblyName System.Printing
 $server=[System.Printing.LocalPrintServer]::new()
 $queue=$server.GetPrintQueue($req.Name)
 $converter=[System.Printing.Interop.PrintTicketConverter]::new($req.Name,1)
 $ticket=$converter.ConvertDevModeToPrintTicket([Convert]::FromBase64String($req.Mode))
 $caps=Read-XmlStream ($queue.GetPrintCapabilitiesAsXml($ticket))
 $doc=Read-XmlStream ($ticket.GetXmlStream())
 $res=Inspect-Ticket $caps $doc $req.Recipe $req.Edit
 if($res.Modified){
   $stream=[IO.MemoryStream]::new()
   $doc.Save($stream)
   $stream.Position=0
   $delta=[System.Printing.PrintTicket]::new($stream)
   $valid=$queue.MergeAndValidatePrintTicket($ticket,$delta)
   if($valid.ConflictStatus.ToString() -eq 'NoConflict'){
     $mode=$converter.ConvertPrintTicketToDevMode($valid.ValidatedPrintTicket,[System.Printing.Interop.BaseDevModeType]::UserDefault)
     $res.Mode=[Convert]::ToBase64String($mode)
   }
 }
 return $res
}
