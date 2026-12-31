$ErrorActionPreference='Stop'
function Norm($s){return ($s -replace '[^a-zA-Z0-9]','').ToLowerInvariant()}
function Find-Control($root,$type,$labels) {
  $cond=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ControlTypeProperty,$type)
  $items=@($root.FindAll([System.Windows.Automation.TreeScope]::Descendants,$cond)|Where-Object {
    $_.Current.ProcessId -eq $req.Process -and $_.Current.IsEnabled -and !$_.Current.IsOffscreen -and (Norm $_.Current.Name) -in $labels
  })
  if($items.Count -eq 1){return $items[0]}
}
function Choose-Item($root,$keys){
  $combo=Find-Control $root ([System.Windows.Automation.ControlType]::ComboBox) @('colormode')
  if(!$combo){return $false}
  $pattern=$combo.GetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern)
  $pattern.Expand()
  Start-Sleep -Milliseconds 160
  try{
    $item=Find-Control $combo ([System.Windows.Automation.ControlType]::ListItem) $keys
    if(!$item){return $false}
    $pick=$item.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern)
    $pick.Select()
    return $pick.Current.IsSelected
  }finally{try{$pattern.Collapse()}catch{}}
}
function Run-Dialog($req){
 Add-Type -AssemblyName UIAutomationClient
 Add-Type -AssemblyName UIAutomationTypes
 $root=[System.Windows.Automation.AutomationElement]::FromHandle([IntPtr][long]$req.Handle)
 if($root.Current.ProcessId -ne $req.Process -or $root.Current.ClassName -ne '#32770'){throw 'Dialog closed'}
 $note=@()
 $keys=if($req.Recipe -eq 'blue'){@('epsonstandard','epsonstandardsrgb')}else{@('epsonvivid')}
 # Never enter Maintenance / Extended Settings, change defaults or accept a dialog.
 $thick=Find-Control $root ([System.Windows.Automation.ControlType]::CheckBox) @('thickpaper','thickpaperandenvelopes')
 if($thick -and !$req.SkipThick){
    $t=$thick.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern)
    $goal=if($req.Recipe -eq 'blue'){'On'}else{'Off'}
    if($t.Current.ToggleState.ToString() -in @('On','Off') -and $t.Current.ToggleState.ToString() -ne $goal){$t.Toggle()}
    if($t.Current.ToggleState.ToString() -eq $goal){$note+='Thick Paper selected in job dialog'}
 }
 if(!$req.SkipColor){
  $tab=Find-Control $root ([System.Windows.Automation.ControlType]::TabItem) @('moreoptions')
  if($tab){
    $tab.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern).Select()
    Start-Sleep -Milliseconds 260
  }
  if(!(Choose-Item $root $keys)){
    $group=Find-Control $root ([System.Windows.Automation.ControlType]::Group) @('colorcorrection')
    if($group){
      $custom=Find-Control $group ([System.Windows.Automation.ControlType]::RadioButton) @('custom')
      if($custom){
        $custom.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern).Select()
        Start-Sleep -Milliseconds 180
        $advanced=Find-Control $group ([System.Windows.Automation.ControlType]::Button) @('advanced')
        if($advanced){
          $advanced.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
          Start-Sleep -Milliseconds 450
          $child=Find-Control $root ([System.Windows.Automation.ControlType]::Window) @('colorcorrection','colorcontrols')
          if($child){
            $ctrl=Find-Control $child ([System.Windows.Automation.ControlType]::RadioButton) @('colorcontrols')
            if($ctrl){$ctrl.GetCurrentPattern([System.Windows.Automation.SelectionItemPattern]::Pattern).Select()}
            if(Choose-Item $child $keys){$note+='Color selected in dialog'}
          }
        }
      }
    }
  }else{$note+='Color selected in dialog'}
 }
 return @{Note=($note -join '. ')}
}
