# Embedded, static Windows PowerShell script. Input is numeric HWND and geometry only.
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
$Automation = [System.Windows.Automation.AutomationElement]
$bounds = [int64[]]($env:CHATAI_AGENT_ARG.Split(','))
$root = $Automation::FromHandle([IntPtr]($bounds[0]))
$focus = $Automation::FocusedElement
$secret = $true
$caption = ''
$uid = ''
if ($null -ne $focus) {
    $secret = $focus.Current.IsPassword
    if (!$secret) {
        $caption = $focus.Current.ControlType.ProgrammaticName + ' ' + $focus.Current.Name
        $uid = $focus.GetRuntimeId() -join '.'
    }
}
$walker = [System.Windows.Automation.TreeWalker]::ControlViewWalker
$items = New-Object System.Collections.Queue
$items.Enqueue(@($root,0))
$names = New-Object System.Text.StringBuilder
$clock = [Diagnostics.Stopwatch]::StartNew()
$count = 0
while (!$secret -and $items.Count -and $count -lt 84 -and $clock.ElapsedMilliseconds -lt 850 -and $names.Length -lt 1900) {
    $item = $items.Dequeue()
    $node = $item[0]
    $depth = $item[1]
    $count++
    try {
        $p = $node.Current
        if ($p.IsPassword -or $p.IsOffscreen) {continue}
        $name = $p.Name -replace '\s+', ' '
        if ($name -and $depth -gt 0) {
            $kind = $p.ControlType.ProgrammaticName.Replace('ControlType.','')
            $r = $p.BoundingRectangle
            $center = ''
            if (!$r.IsEmpty -and $r.Width -gt 0 -and $r.Height -gt 0) {
                $x = [int](($r.X + $r.Width/2 - $bounds[1]) * $bounds[5] / $bounds[3])
                $y = [int](($r.Y + $r.Height/2 - $bounds[2]) * $bounds[6] / $bounds[4])
                if ($x -ge 0 -and $x -lt $bounds[5] -and $y -ge 0 -and $y -lt $bounds[6]) { $center = "($x,$y)" }
            }
            $null = $names.AppendLine(("$depth/$kind$center " + $name.Substring(0,[Math]::Min(84,$name.Length))))
        }
        if ($depth -ge 12) {continue}
        $child = $walker.GetFirstChild($node)
        while ($null -ne $child -and $items.Count -lt 84 -and $clock.ElapsedMilliseconds -lt 850) {
            $items.Enqueue(@($child,($depth+1)))
            $child = $walker.GetNextSibling($child)
        }
    } catch {continue}
}
@{Tree=$names.ToString();Focus=$caption;UID=$uid;Secret=$secret} | ConvertTo-Json -Compress
