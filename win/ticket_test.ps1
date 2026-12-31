. "$PSScriptRoot/ticket.ps1"
$base='<root xmlns:e="urn:epson"><Feature name="e:PageColorMode"><Option name="e:EPSONStandard"/></Feature><Feature name="e:ThickPaperAndEnvelopes"><Option name="e:On"/></Feature></root>'
$caps=[xml]$base.Replace('<Option name="e:EPSONStandard"/>','<Option name="e:EPSONStandard"/><Option name="e:EPSONVivid"/>').Replace('<Option name="e:On"/>','<Option name="e:On"/><Option name="e:Off"/>')
$doc=[xml]$base
$a=Inspect-Ticket $caps $doc 'blue' $false
if($a.Modified -or $a.Color -ne 'matched' -or $a.Thick -ne 'matched'){throw 'blue'}
$b=Inspect-Ticket $caps $doc 'matte' $true
if(!$b.Modified -or $b.Color -ne 'different'){throw 'edit'}
$c=Inspect-Ticket $caps $doc 'index' $false
if($c.Color -ne 'matched' -or $c.Thick -ne 'matched'){throw 'round trip'}
$d=Inspect-Ticket ([xml]'<root/>') $doc 'blue' $true
if($d.Modified -or $d.Thick){throw 'unsupported'}
'Ticket checks passed'
. "$PSScriptRoot/assistant.ps1"
if((Norm 'EPSON Standard (sRGB)') -ne 'epsonstandardsrgb'){throw 'UI match'}
if($env:OS -eq 'Windows_NT'){
 Add-Type -AssemblyName ReachFramework
 Add-Type -AssemblyName System.Printing
 Add-Type -AssemblyName UIAutomationClient
 Add-Type -AssemblyName UIAutomationTypes
 [System.Printing.Interop.PrintTicketConverter].FullName
 [System.Printing.Interop.BaseDevModeType]::UserDefault
 [System.Windows.Automation.SelectionItemPattern]::Pattern.ProgrammaticName
 [System.Windows.Automation.ControlType]::TabItem.ProgrammaticName
 $stream=[IO.MemoryStream]::new([Text.Encoding]::UTF8.GetBytes($base))
 $check=Read-XmlStream $stream
 if(!$check.DocumentElement){throw 'XML load failed'}
}
$mock=[xml]'<root xmlns:psk="urn:print"><Feature name="psk:PageOutputQuality"><Option name="psk:Normal"/><Option name="psk:High"/></Feature><Feature name="psk:PageBorderless"><Option name="psk:Borderless"/><Option name="psk:None"/></Feature><Feature name="psk:PageColorManagement"><Option name="psk:Driver"/></Feature></root>'
$active=[xml]'<root xmlns:psk="urn:print"><Feature name="psk:PageOutputQuality"><Option name="psk:Normal"/></Feature><Feature name="psk:PageBorderless"><Option name="psk:Borderless"/></Feature><Feature name="psk:PageColorManagement"><Option name="psk:Driver"/></Feature></root>'
$r=Inspect-Ticket $mock $active 'matte' $true
if($r.Color -or !$r.Modified -or $r.States.Quality -ne 'different' -or $r.Features[0] -notmatch 'psk:Normal, psk:High'){throw 'Quality lookup'}
$r=Inspect-Ticket $mock $active 'matte' $false
if($r.States.Quality -ne 'matched' -or $r.States.Borderless -ne 'matched'){throw 'Quality readback'}
