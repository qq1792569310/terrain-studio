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
$summary=[ordered]@{ready=$false;mode=$runMode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;actualGPUExecuted=$false;limitations=@('仅R1实际改动的editdoc/render/sceneimport/app/observe/nativehost六包；不运行未改cmd、NativeRuntime合同、整仓、FW全集或普通FPS','CPU/race与实际Vulkan分开记录；仅两个明确GPU条件skip可接受，逐包逐前缀检查实际通过，skip不冒通过','普通窗口、作者命令、保存审计与重开仍需根集中验收')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $verificationInput.GoPath $verificationInput.CCPath $verificationInput.CXXPath $verificationInput.WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';if($verificationInput.ExpectedSourceSHA -and $beforeGit.head -cne $verificationInput.ExpectedSourceSHA){throw '当前HEAD不是指定验证来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $summary['source']=[ordered]@{sha=$beforeGit.head;before=$beforeGit;fingerprint=Get-V3Fingerprint $beforeFiles;preserved=$false}
  $summary['tools']=[ordered]@{go=$ctx.Go;goSHA256=Get-V3SHA $ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX};$summary['childEnvironment']=$ctx.GoEnvironment
  $packages=@('./internal/editdoc','./internal/render','./internal/sceneimport','./internal/app','./internal/observe','./internal/nativehost')
  $selector='^(TestResident|TestKKWE|TestTerrain|TestRenderer|TestSceneImport|TestController|TestObserve|TestNativeUI|TestNativeInput)'
  $gpuName='TestRendererActualVulkanR1GroundMaterialShadeAndEdits'
  $gpuConditionalTests=@('TestRendererActualVulkanPersistentEditsFacesAndCompletion',$gpuName)
  $requiredFamilies=[ordered]@{
    'terrainstudiokaijuv3/internal/editdoc'=@('TestResident','TestKKWE')
    'terrainstudiokaijuv3/internal/render'=@('TestTerrain','TestRenderer')
    'terrainstudiokaijuv3/internal/sceneimport'=@('TestSceneImport')
    'terrainstudiokaijuv3/internal/app'=@('TestController')
    'terrainstudiokaijuv3/internal/observe'=@('TestObserve')
    'terrainstudiokaijuv3/internal/nativehost'=@('TestNativeUI','TestNativeInput')
  }
  $arguments=@('test','-json','-count=1','-timeout=15m')
  if($runMode -ceq 'race'){$arguments+='-race'}
  if($runMode -ceq 'gpu'){
    $packages=@('./internal/render');$selector='^TestRendererActualVulkanR1GroundMaterialShadeAndEdits$';$ctx.Environment.TERRAIN_V3_GPU_TEST='1'
    $requiredFamilies=[ordered]@{'terrainstudiokaijuv3/internal/render'=@($gpuName)}
  }else{$ctx.Environment.TERRAIN_V3_GPU_TEST='0'}
  $arguments+=@('-run',$selector)+$packages
  $summary['packages']=$packages;$summary['selector']=$selector;$summary['command']=[ordered]@{executable=$ctx.Go;arguments=$arguments;gpuEnvironment=$ctx.Environment.TERRAIN_V3_GPU_TEST}
  $phase='相关Go合同';$runResult=Invoke-V3Process $ctx $ctx.Go $arguments 'go-test';$summary.exitCode=$runResult.exitCode
  $phase='实际日志归纳';$events=@()
  foreach($line in [IO.File]::ReadLines($runResult.stdoutPath)){if($line.Trim().Length){$events+=($line|ConvertFrom-Json -ErrorAction Stop)}}
  $main=[ordered]@{pass=0;fail=0;skip=0};$sub=[ordered]@{pass=0;fail=0;skip=0};$packageCounts=[ordered]@{pass=0;fail=0;skip=0};$skips=@();$failures=@();$mainResults=@{};$packageResults=@{};$terminalErrors=@()
  foreach($event in $events){
    if($event.Action -notin @('pass','fail','skip')){continue}
    $hasTest=$event.PSObject.Properties['Test'] -and $event.Test
    if($hasTest){
      if($event.Test.Contains('/')){$sub[$event.Action]++}else{
        $main[$event.Action]++;$key=$event.Package+':'+$event.Test
        if($mainResults.ContainsKey($key)){$terminalErrors+='重复主合同结束事件：'+$key}else{$mainResults[$key]=[pscustomobject]@{package=$event.Package;test=$event.Test;action=$event.Action}}
      }
      if($event.Action -ceq 'skip'){$skips+=[ordered]@{package=$event.Package;test=$event.Test}};if($event.Action -ceq 'fail'){$failures+=[ordered]@{package=$event.Package;test=$event.Test}}
    }else{
      $packageCounts[$event.Action]++
      if($packageResults.ContainsKey($event.Package)){$terminalErrors+='重复包结束事件：'+$event.Package}else{$packageResults[$event.Package]=$event.Action}
      if($event.Action -ceq 'fail'){$failures+=[ordered]@{package=$event.Package;test=$null}}
    }
  }
  $summary['counts']=[ordered]@{main=$main;sub=$sub;packages=$packageCounts};$summary['skips']=$skips;$summary['failures']=$failures
  $summary['stdout']=[ordered]@{path=$runResult.stdoutPath;sha256=Get-V3SHA $runResult.stdoutPath};$summary['stderr']=[ordered]@{path=$runResult.stderrPath;sha256=Get-V3SHA $runResult.stderrPath}
  # 不能以另一个包/前缀通过来掩盖漏选或全skip，也不以重复JSON结束事件虚增计数。
  $coverage=@();$coverageErrors=@($terminalErrors)
  foreach($packageName in $requiredFamilies.Keys){
    if(!$packageResults.ContainsKey($packageName) -or $packageResults[$packageName] -cne 'pass'){$coverageErrors+='缺少实际成功包：'+$packageName}
    foreach($prefix in $requiredFamilies[$packageName]){
      $selected=@($mainResults.Values|Where-Object {$_.package -ceq $packageName -and $_.test.StartsWith($prefix,[StringComparison]::Ordinal)})
      $passed=@($selected|Where-Object {$_.action -ceq 'pass'})
      $coverage+=[ordered]@{package=$packageName;prefix=$prefix;mainTerminal=$selected.Count;mainPass=$passed.Count}
      if(!$passed.Count){$coverageErrors+='前缀无实际通过：'+$packageName+':'+$prefix}
    }
  }
  foreach($packageName in $packageResults.Keys){if(!$requiredFamilies.Contains($packageName)){$coverageErrors+='出现未选包：'+$packageName}}
  $gpuPass=@($mainResults.Values|Where-Object {$_.package -ceq 'terrainstudiokaijuv3/internal/render' -and $_.action -ceq 'pass' -and $_.test.StartsWith('TestRendererActualVulkan',[StringComparison]::Ordinal)})
  $unexpectedSkips=@()
  if($runMode -ceq 'gpu'){
    $unexpectedSkips=@($skips)
  }else{
    $unexpectedSkips=@($skips|Where-Object {$_.package -cne 'terrainstudiokaijuv3/internal/render' -or $_.test -cnotin $gpuConditionalTests})
    foreach($gpuTest in $gpuConditionalTests){$key='terrainstudiokaijuv3/internal/render:'+$gpuTest;if(!$mainResults.ContainsKey($key) -or $mainResults[$key].action -cne 'skip'){$coverageErrors+='CPU/race缺少已关闭GPU门的明确skip：'+$gpuTest}}
    if($main.skip -ne $gpuConditionalTests.Count -or $sub.skip -ne 0){$coverageErrors+='CPU/race的skip数量或层级不符'}
  }
  if($unexpectedSkips.Count){$coverageErrors+='存在未授权skip'}
  $summary['coverage']=$coverage;$summary['coverageErrors']=$coverageErrors;$summary['unexpectedSkips']=$unexpectedSkips
  $summary['allowedConditionalSkips']=@();if($runMode -cne 'gpu'){$summary.allowedConditionalSkips=$gpuConditionalTests}
  $summary.actualGPUExecuted=$runMode -ceq 'gpu' -and $gpuPass.Count -eq 1 -and $gpuPass[0].test -ceq $gpuName -and $main.pass -eq 1 -and $main.skip -eq 0 -and $sub.skip -eq 0 -and $main.fail -eq 0 -and $runResult.exitCode -eq 0
  $phase='前后来源守卫';$afterGit=Get-V3GitState $ctx 'after';$afterFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-after.json') ($afterFiles|ConvertTo-Json -Depth 5)
  $preserved=($beforeGit|ConvertTo-Json -Compress) -ceq ($afterGit|ConvertTo-Json -Compress) -and (Get-V3Fingerprint $beforeFiles) -ceq (Get-V3Fingerprint $afterFiles)
  $summary.source['after']=$afterGit;$summary.source.preserved=$preserved
  if(!$preserved){throw '相关验证期间实际源码或依赖身份漂移，不能接受该次结果'}
  if($runResult.exitCode -ne 0 -or $main.fail -ne 0 -or $sub.fail -ne 0 -or $packageCounts.fail -ne 0){throw "相关合同失败；保留实际原始日志，exit=$($runResult.exitCode)"}
  if($coverageErrors.Count -or $main.pass -eq 0 -or $packageCounts.pass -ne $packages.Count -or $packageCounts.skip -ne 0){throw '相关选择器、逐包/前缀覆盖、结束计数或条件skip合同不符'}
  if($runMode -ceq 'gpu' -and !$summary.actualGPUExecuted){throw 'GPU门未实际通过或出现skip；不计实际Vulkan验收'}
  if($runMode -cne 'gpu' -and $gpuPass.Count){throw 'CPU/race窗口意外执行了实际GPU门'}
  $summary.ready=$true;$summary.exitCode=0
} catch {$failure=$_;$summary.ready=$false;if($summary.exitCode -eq 0){$summary.exitCode=1};$summary['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally {$summary['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'summary.json') ($summary|ConvertTo-Json -Depth 12)}
$summary|ConvertTo-Json -Depth 12
if($failure){throw $failure}
