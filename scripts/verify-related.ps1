#Requires -Version 7.0
param(
  [ValidateSet('cpu','race','gpu')][string]$Mode='cpu',
  [string]$RunName='',
  [string]$RecordDirectory='',
  [string]$ExpectedSourceSHA='',
  [string]$GoPath='',
  [string]$CCPath='',
  [string]$CXXPath='',
  [string]$WindresPath=''
)

# 只导入同目录的进程/身份守卫；LibraryOnly不执行构建。
$verificationInput=@{Mode=$Mode;RunName=$RunName;RecordDirectory=$RecordDirectory;ExpectedSourceSHA=$ExpectedSourceSHA;GoPath=$GoPath;CCPath=$CCPath;CXXPath=$CXXPath;WindresPath=$WindresPath}
. (Join-Path $PSScriptRoot 'build.ps1') -LibraryOnly
$ErrorActionPreference='Stop';Set-StrictMode -Version Latest
$project=Split-Path -Parent $PSScriptRoot
if((Get-Content -LiteralPath (Join-Path $project 'go.mod') -Raw) -notmatch '(?m)^module terrainstudiokaijuv3\s*$'){throw '验证入口不在独立V3模块'}
$runMode=$verificationInput.Mode;$run=$verificationInput.RunName
if(!$run){$run='related-'+$runMode+'-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'-'+[guid]::NewGuid().ToString('N').Substring(0,8)}
if($run -notmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$'){throw 'RunName仅允许有界ASCII字母、数字、点、下划线和连字符'}
$record=$verificationInput.RecordDirectory;if(!$record){$record=Join-Path $project ('tmp/verification/'+$run)}
$record=[IO.Path]::GetFullPath($record,$project);New-V3RunDirectory $record (Join-Path $project 'tmp')
$summary=[ordered]@{ready=$false;mode=$runMode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;actualGPUExecuted=$false;limitations=@('仅当前首期六个实际改动包及直接相关cmd主包合同；不运行整仓、FW全集或普通FPS','CPU/race与实际Vulkan分开记录；skip不冒通过','普通窗口、作者命令、保存审计与重开仍需根集中验收')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $verificationInput.GoPath $verificationInput.CCPath $verificationInput.CXXPath $verificationInput.WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';if($verificationInput.ExpectedSourceSHA -and $beforeGit.head -cne $verificationInput.ExpectedSourceSHA){throw '当前HEAD不是指定验证来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $summary['source']=[ordered]@{sha=$beforeGit.head;before=$beforeGit;fingerprint=Get-V3Fingerprint $beforeFiles;preserved=$false}
  $summary['tools']=[ordered]@{go=$ctx.Go;goSHA256=Get-V3SHA $ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX};$summary['childEnvironment']=$ctx.GoEnvironment
  $packages=@('./internal/editdoc','./internal/render','./internal/sceneimport','./internal/app','./internal/observe','./internal/nativehost','./cmd/terrain-studio')
  $selector='^(TestResident|TestTerrain|TestRenderer|TestSceneImport|TestController|TestObserve|TestNativeRuntime|TestProjectRoot)'
  $arguments=@('test','-json','-count=1','-timeout=15m')
  if($runMode -ceq 'race'){$arguments+='-race'}
  if($runMode -ceq 'gpu'){
    $packages=@('./internal/render');$selector='^TestRendererActualVulkanPersistentEditsFacesAndCompletion$';$ctx.Environment.TERRAIN_V3_GPU_TEST='1'
  }else{$ctx.Environment.TERRAIN_V3_GPU_TEST='0'}
  $arguments+=@('-run',$selector)+$packages
  $summary['packages']=$packages;$summary['selector']=$selector;$summary['command']=[ordered]@{executable=$ctx.Go;arguments=$arguments;gpuEnvironment=$ctx.Environment.TERRAIN_V3_GPU_TEST}
  $phase='相关Go合同';$runResult=Invoke-V3Process $ctx $ctx.Go $arguments 'go-test';$summary.exitCode=$runResult.exitCode
  $phase='实际日志归纳';$events=@()
  foreach($line in [IO.File]::ReadLines($runResult.stdoutPath)){if($line.Trim().Length){$events+=($line|ConvertFrom-Json -ErrorAction Stop)}}
  $main=[ordered]@{pass=0;fail=0;skip=0};$sub=[ordered]@{pass=0;fail=0;skip=0};$packageCounts=[ordered]@{pass=0;fail=0;skip=0};$skips=@();$failures=@()
  foreach($event in $events){
    if($event.Action -notin @('pass','fail','skip')){continue}
    $hasTest=$event.PSObject.Properties['Test'] -and $event.Test
    if($hasTest){if($event.Test.Contains('/')){$sub[$event.Action]++}else{$main[$event.Action]++};if($event.Action -ceq 'skip'){$skips+=[ordered]@{package=$event.Package;test=$event.Test}};if($event.Action -ceq 'fail'){$failures+=[ordered]@{package=$event.Package;test=$event.Test}}}
    else{$packageCounts[$event.Action]++;if($event.Action -ceq 'fail'){$failures+=[ordered]@{package=$event.Package;test=$null}}}
  }
  $summary['counts']=[ordered]@{main=$main;sub=$sub;packages=$packageCounts};$summary['skips']=$skips;$summary['failures']=$failures
  $summary['stdout']=[ordered]@{path=$runResult.stdoutPath;sha256=Get-V3SHA $runResult.stdoutPath};$summary['stderr']=[ordered]@{path=$runResult.stderrPath;sha256=Get-V3SHA $runResult.stderrPath}
  $gpuName='TestRendererActualVulkanPersistentEditsFacesAndCompletion'
  $gpuPass=@($events|Where-Object {$_.Action -ceq 'pass' -and $_.PSObject.Properties['Test'] -and $_.Test -ceq $gpuName})
  $summary.actualGPUExecuted=$runMode -ceq 'gpu' -and $gpuPass.Count -eq 1 -and $main.skip -eq 0 -and $main.fail -eq 0 -and $runResult.exitCode -eq 0
  $phase='前后来源守卫';$afterGit=Get-V3GitState $ctx 'after';$afterFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-after.json') ($afterFiles|ConvertTo-Json -Depth 5)
  $preserved=($beforeGit|ConvertTo-Json -Compress) -ceq ($afterGit|ConvertTo-Json -Compress) -and (Get-V3Fingerprint $beforeFiles) -ceq (Get-V3Fingerprint $afterFiles)
  $summary.source['after']=$afterGit;$summary.source.preserved=$preserved
  if(!$preserved){throw '相关验证期间实际源码或依赖身份漂移，不能接受该次结果'}
  if($runResult.exitCode -ne 0 -or $main.fail -ne 0 -or $sub.fail -ne 0 -or $packageCounts.fail -ne 0){throw "相关合同失败；保留实际原始日志，exit=$($runResult.exitCode)"}
  if($main.pass -eq 0 -or $packageCounts.pass -ne $packages.Count){throw '相关选择器没有形成预期实际包/主合同通过记录'}
  if($runMode -ceq 'gpu' -and !$summary.actualGPUExecuted){throw 'GPU门未实际通过或出现skip；不计实际Vulkan验收'}
  if($runMode -cne 'gpu' -and $gpuPass.Count){throw 'CPU/race窗口意外执行了实际GPU门'}
  $summary.ready=$true;$summary.exitCode=0
} catch {$failure=$_;$summary.ready=$false;if($summary.exitCode -eq 0){$summary.exitCode=1};$summary['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally {$summary['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'summary.json') ($summary|ConvertTo-Json -Depth 12)}
$summary|ConvertTo-Json -Depth 12
if($failure){throw $failure}
