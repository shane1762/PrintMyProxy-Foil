$ErrorActionPreference='Stop'
function Norm($s){return ($s -replace '[^a-zA-Z0-9]','').ToLowerInvariant()}
function Find-Control($root,$type,$labels) {
  $cond=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,$type)
  $items=@($root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$cond)|Where-Object {
    $_.Current.ProcessId -eq $req.Process -and $_.Current.IsEnabled -and !$_.Current.IsOffscreen -and (Norm $_.Current.Name) -in $labels
  })
  if($items.Count -eq 1){return $items[0]}
}
function Select-Control($node){
 if(!$node){return $false}
 $p=$node.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern)
 if(!$p.Current.IsSelected){$p.Select();Start-Sleep -Milliseconds 160}
 return $p.Current.IsSelected
}
function Set-Check($root,$keys,$on){
 $node=Find-Control $root ([System.Windows.Automation.ControlType]::CheckBox) $keys
 if(!$node){return $false}
 $t=$node.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern)
 $target=if($on){'On'}else{'Off'}
 if($t.Current.ToggleState.ToString() -notin @('On','Off')){return $false}
 if($t.Current.ToggleState.ToString() -ne $target){$t.Toggle();Start-Sleep -Milliseconds 120}
 return $t.Current.ToggleState.ToString() -eq $target
}
function Choose-Item($root,$label,$keys){
 $combo=Find-Control $root ([System.Windows.Automation.ControlType]::ComboBox) @($label)
 if(!$combo){
   # Epson sometimes exposes a static label and its drop-down as siblings.
   $text=Find-Control $root ([System.Windows.Automation.ControlType]::Text) @($label)
   if(!$text){return $false}
   $r=$text.Current.BoundingRectangle
   $cond=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,[System.Windows.Automation.ControlType]::ComboBox)
   $near=@($root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$cond)|Where-Object {
    $b=$_.Current.BoundingRectangle
    $_.Current.ProcessId -eq $req.Process -and $_.Current.IsEnabled -and !$_.Current.IsOffscreen -and $b.Left -ge $r.Left -and $b.Top -le ($r.Top+$r.Height/2) -and $b.Bottom -ge ($r.Top+$r.Height/2)
   })
   if($near.Count -ne 1){return $false}
   $combo=$near[0]
 }
 $pattern=$combo.GetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern)
 $pattern.Expand()
 Start-Sleep -Milliseconds 180
 try{
   $item=Find-Control $combo ([System.Windows.Automation.ControlType]::ListItem) $keys
   return (Select-Control $item)
 }finally{try{$pattern.Collapse()}catch{}}
}
function Select-Tab($root,$name){
 $tab=Find-Control $root ([System.Windows.Automation.ControlType]::TabItem) @($name)
 return (Select-Control $tab)
}
function Run-Dialog($req){
 Add-Type -AssemblyName UIAutomationClient
 Add-Type -AssemblyName UIAutomationTypes
 $root=[System.Windows.Automation.AutomationElement]::FromHandle([IntPtr][long]$req.Handle)
 if($root.Current.ProcessId -ne $req.Process -or $root.Current.ClassName -ne '#32770'){throw 'Dialog closed'}
 $note=@()
 $keys=if($req.Recipe -eq 'blue'){@('epsonstandard','epsonstandardsrgb')}else{@('epsonvivid')}
 if($req.ColorWindow){
   if((Norm $root.Current.Name) -notin @('colorcorrection','colorcontrols')){throw 'Unexpected dialog'}
   $ctrl=Find-Control $root ([System.Windows.Automation.ControlType]::RadioButton) @('colorcontrols')
   if((Select-Control $ctrl) -and (Choose-Item $root 'colormode' $keys)){return @{Note='Color Controls selected'}}
   return @{Note='Review Color Controls in Epson'}
 }
 # Only the owned job dialog. Never navigate to global Maintenance preferences.
 try{[void](Select-Tab $root 'main')}catch{}
 try{if(Choose-Item $root 'quality' @('high')){$note+='High selected'}}catch{}
 try{if(Set-Check $root @('borderless') $false){$note+='Borderless off'}}catch{}
 try{if(!$req.SkipThick -and (Set-Check $root @('thickpaper','thickpaperandenvelopes') ($req.Recipe -eq 'blue'))){$note+='Job thickness selected'}}catch{}
 try{[void](Select-Tab $root 'moreoptions')}catch{}
 try{if(Set-Check $root @('bidirectionalprinting') $false){$note+='Bidirectional off'}}catch{}
 try{if(Set-Check $root @('reduceenlargedocument') $false){$note+='Scaling off'}}catch{}
 try{
   $custom=Find-Control $root ([System.Windows.Automation.ControlType]::RadioButton) @('custom')
   if(Select-Control $custom){
     $advanced=Find-Control $root ([System.Windows.Automation.ControlType]::Button) @('advanced')
     if($advanced){
       $advanced.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
     }
   }
 }catch{}
 return @{Note=($note -join '. ')}
}
