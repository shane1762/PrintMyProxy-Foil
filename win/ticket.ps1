$ErrorActionPreference='Stop'
function KeyOf($value) {
  return (($value -split ':')[-1] -replace '[^a-zA-Z0-9]','').ToLowerInvariant()
}
function Caption($node) {
  $v=$node.SelectSingleNode("./*[local-name()='Property' and substring-after(@name,':')='DisplayName']/*[local-name()='Value']")
  if($v){return $v.InnerText}
  return ''
}
function Option-Label($node){
  $caption=Caption $node
  $id=$node.GetAttribute('name')
  $values=@($node.SelectNodes("./*[local-name()='ScoredProperty']/*[local-name()='Value']") | Where-Object {$_.InnerText -match '^[0-9]{1,7}$'} | ForEach-Object {$_.InnerText})
  $desc=$id
  if($caption){$desc="$caption [$id]"}
  if($values.Count){$desc+=" ("+($values -join ' x ')+")"}
  if(!$desc){$desc='Unnamed'}
  return ($desc -replace '[\x00-\x1f]',' ').Trim()
}
function Inspect-Ticket($caps,$doc,$recipe,$edit) {
  $result=[ordered]@{}
  $modified=$false
  $list=@()
  $states=@{}
  $actual=@{}
  $blue=$recipe -eq 'blue'
  $media=switch($recipe){'blue'{'^premiumphotopapersemigloss$'} 'index'{'^(plainpaper|plainpaperbrightwhitepaper|plain)$'} default{'^premiumpresentationpapermatte$'}}
  foreach($f in $caps.SelectNodes("/*/*[local-name()='Feature']")){
    $id=$f.GetAttribute('name')
    $key=KeyOf $id
    $title=KeyOf (Caption $f)
    $feature=@($doc.SelectNodes("/*/*[local-name()='Feature']")|Where-Object {$_.GetAttribute('name') -ceq $id})
    $existing=@()
    if($feature.Count -eq 1){$existing=@($feature[0].SelectNodes("./*[local-name()='Option']"))}
    $items=@($f.SelectNodes("./*[local-name()='Option']"))
    $now='not reported'
    if($existing.Count -eq 1){
      $now=Option-Label $existing[0]
      $selected=@($items|Where-Object {$_.GetAttribute('name') -ceq $existing[0].GetAttribute('name')})
      if($selected.Count -eq 1){$now=Option-Label $selected[0]}
    }
    $names=@($items|ForEach-Object {Option-Label $_})
    $list+=("$id | current = $now | options = "+($names -join ', '))
    $kind=''
    $targets=''
    switch -Regex ($key){
      '^pageoutputquality$' {$kind='Quality'; $targets='^high$'}
      '^pageborderless$' {$kind='Borderless'; $targets='^(none|off|disabled)$'}
      '^pageinputbin$' {$kind='Tray ID'; $targets='^rearpaperfeeder$'}
      '^pagemediatype$' {$kind='Media ID'; $targets=$media}
      '^(page|job|document)?(ep|epson)?(bidirectionalprinting|bidirectional|highspeedprinting)$' {$kind='Bidirectional';$targets='^(off|false|disable|disabled)$'}
      '^(page|job|document)?(epson|ep)?(colorcontrols|colormode|colormanagementmode|coloradjustmentmode|colorcorrectionmode|colormanagement)$' {$kind='Color'}
      '^(page|job|document)?(epson|ep)?thickpaper(andenvelopes?)?(mode)?$' {$kind='Thick'}
    }
    if($title -eq 'colormode'){$kind='Color'}
    if($title -in @('thickpaper','thickpaperandenvelopes')){$kind='Thick'}
    if(!$kind){continue}
    if($kind -eq 'Color'){
      $targets=if($blue){'^(epsonstandard|epsonstandardsrgb)$'}else{'^epsonvivid$'}
    }
    if($kind -eq 'Thick'){
      $targets=if($blue){'^(on|true|enabled|enable|thickpaperon)$'}else{'^(off|false|disabled|disable|thickpaperoff)$'}
    }
    $options=@($items|Where-Object {
      (KeyOf $_.GetAttribute('name')) -match $targets -or (KeyOf (Caption $_)) -match $targets
    })
    if($options.Count -ne 1 -or $existing.Count -ne 1){continue}
    $opt=$options[0].GetAttribute('name')
    if(!$opt -or !$existing[0].GetAttribute('name')){continue}
    if($opt.Contains(':')){
      $prefix=$opt.Split(':')[0]
      if(!$options[0].GetNamespaceOfPrefix($prefix) -or $options[0].GetNamespaceOfPrefix($prefix) -cne $existing[0].GetNamespaceOfPrefix($prefix)){continue}
    }
    if($states.ContainsKey($kind)){throw 'Ambiguous driver options'}
    $match=$existing[0].GetAttribute('name') -ceq $opt
    $states[$kind]=if($match){'matched'}else{'different'}
    $actual[$kind]=$now
    if($kind -in @('Color','Thick')){$result[$kind]=$states[$kind]}
    if($edit -and !$match -and !$existing[0].HasChildNodes -and $options[0].GetAttribute('constrained') -notmatch 'DeviceSettings|PrintTicket|AdminSettings'){
      $existing[0].SetAttribute('name',$opt)
      $modified=$true
    }
  }
  $result.States=$states
  $result.Actual=$actual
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
