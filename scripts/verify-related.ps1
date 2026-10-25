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

# LibraryOnly只导入既有工具/进程/身份守卫，不执行构建。
$verificationInput=@{Mode=$Mode;RunName=$RunName;RecordDirectory=$RecordDirectory;ExpectedSourceSHA=$ExpectedSourceSHA;GoPath=$GoPath;CCPath=$CCPath;CXXPath=$CXXPath;WindresPath=$WindresPath}
. (Join-Path $PSScriptRoot 'build.ps1') -LibraryOnly
$ErrorActionPreference='Stop';Set-StrictMode -Version Latest
$project=Split-Path -Parent $PSScriptRoot
if((Get-Content -LiteralPath (Join-Path $project 'go.mod') -Raw) -notmatch '(?m)^module terrainstudiokaijuv3\s*$'){throw '验证入口不在独立V3模块'}
$runMode=$verificationInput.Mode;$run=$verificationInput.RunName
if(!$run){$run='r13-related-'+$runMode+'-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'-'+[guid]::NewGuid().ToString('N').Substring(0,8)}
if($run -notmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$'){throw 'RunName仅允许有界ASCII字母、数字、点、下划线和连字符'}
$record=$verificationInput.RecordDirectory;if(!$record){$record=Join-Path $project ('tmp/verification/'+$run)}
$record=[IO.Path]::GetFullPath($record,$project);New-V3RunDirectory $record (Join-Path $project 'tmp')
$summary=[ordered]@{ready=$false;version='0.14.0';mode=$runMode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;actualGPUExecuted=$false;limitations=@('仅R13完整PRE2/shore/135及真实共享调用的七包79主（41新38直接旧）；不扩整仓或旧大GPU矩阵','CPU/race与唯一实际Vulkan主分开，零skip且真实非零退出必须失败','唯一GPU九独立控点、五图像复制加一无图旧包；真实shore/退休/暖GPU；HTTP/MCP作者与保存新PID另由根验收')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $verificationInput.GoPath $verificationInput.CCPath $verificationInput.CXXPath $verificationInput.WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';if($verificationInput.ExpectedSourceSHA -and $beforeGit.head -cne $verificationInput.ExpectedSourceSHA){throw '当前HEAD不是指定验证来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $summary['source']=[ordered]@{sha=$beforeGit.head;before=$beforeGit;fingerprint=Get-V3Fingerprint $beforeFiles;preserved=$false}
  $summary['tools']=[ordered]@{go=$ctx.Go;goSHA256=Get-V3SHA $ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX};$summary['childEnvironment']=$ctx.GoEnvironment
  # R13七包79主逐名冻结：41新与38实际共享旧；不依赖tmp计划作运行输入。
  $plans=@(
    [ordered]@{path='./internal/war3/mdx';families=@();exact=@('TestR13PRE2AuxGlobalAcrossDocumentsAndSnapshotsAreReadOnly','TestR13PRE2BudgetsPrecedeCRTAndWholeCandidateCopies','TestR13PRE2ConstructorCloneHeldAndSharedCRT','TestR13PRE2DefinitionPureFXAndNativeStageWords','TestR13PRE2LocalRandomTableAndAllSixDraws','TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem','TestR13PRE2PoolGrowthReservesWholeNewArrays','TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL','TestR13PRE2PublicationPostorderAndNativeGlobalSkip','TestR13PRE2PublishDeltaNativeIntegerAndPause','TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation','TestR13PRE2SharedTransformAndShoreWorldNativeLeaf','TestR13PRE2SourceColorLineHeadTailAndZeroLife','TestR13PRE2StageIndependentReferenceAndZeroSegments','TestR13PRE2TracksTRSPivotAndCurrentDrawWorld','TestR13PRE2WeightedStandNativeRarityAndDrawCount');expectedMain=16},
    [ordered]@{path='./internal/war3/water';families=@();exact=@('TestR13ShoreAllNativeMasksAndLastWetCorner','TestR13ShoreReaderOverlaySameH7AndError','TestR13ShoreStrictWavesDepthAndNativeGates','TestR13ShoreWarmNearestWaterWordAndPhase','TestR5WaterGroundRampReferenceAndBorders','TestR5WaterGroundPatchFreezeAndInputFailures','TestR5WaterGroundLow18NestedOrientation');expectedMain=7},
    [ordered]@{path='./internal/editdoc';families=@();exact=@('TestR13WaterLimitsAllHeightToolsIndependentReference','TestR13WaterLimitsNativeFloorsHistoryAndRejection','TestKKWEHeightBrushReference','TestKKWEStrokeLifecycleAndRetry','TestR12NoiseNativeReference','TestR10CliffRecursiveAndHeightTailReference','TestR11RampNativeDirectionsAndCompleteSevenByteReference');expectedMain=7},
    [ordered]@{path='./internal/observe';families=@();exact=@('TestR13EditorProfileDiscoveryAndOmittedLegacyDTO','TestR13EditorProfileOpenOnlyRESTAndMCP','TestR13PRE2PNGUsesFrozenCompletedHash','TestR10MCPDiscoveryAndTerrainCommandsUseRealQueue','TestR10MCPStrictEnvelopeSessionAndBoundedResults','TestObservePNGHTTPFileAndLease');expectedMain=6},
    [ordered]@{path='./internal/render';families=@();exact=@('TestR13PRE2BudgetAndGPUPrepareRetry','TestR13PRE2DerivedRecoveryAndRetirement','TestR13PRE2FlightCopyOnWriteAndReceipt','TestR13PRE2FrameIdentityAndFailureAtomicity','TestR13PRE2LocalDepthHeapAndCommonQueue','TestR13PRE2MaterialsAndBindingIdentity','TestR13PRE2PureAndMixedSources','TestR13PRE2QuadNativeReference','TestR13PRE2ResidentDrawDirectory','TestR13PRE2XYQuadAndZeroStageReference','TestR3RendererClassicPersistentDefinitionAndSourceTokens','TestR3RendererOrderComparatorAndWholeLayerConsumer','TestR3RendererPagesOwnedUniformAndLeaseReuse','TestR3RendererRecoveryCheckpointAndOrderedTail','TestR4RendererSnapshotReferenceBodiesAndQueues','TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle','TestR11TerrainScheduleOldNeighborSeamAndPending','TestR11TerrainScheduleScopeRaceAndReplay','TestR3RendererMaterialSamplerAndPipeline');expectedMain=19},
    [ordered]@{path='./internal/app';families=@();exact=@('TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort','TestR13EffectsIntegerClockPauseWarmAndFrozenInput','TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback','TestR3ControllerClockRealFlagsPauseSpeedAndSuspend','TestR3ControllerWarmAddAndTransformKeepSparseAnchors','TestR3ControllerModelRecoveryPreservesClockAndWholeTail','TestR5ControllerWaterCumulativeMillisecondsKeepSubMillisecondRemainder','TestR5ControllerWaterRecoveryKeepsAcceptedPhaseAndWholeAuthorTail','TestR8ControllerProcessBindingAndRecovery','TestR11ControllerRampScheduleOwnerInputAndScopeQueue','TestR12ControllerNoiseQueueOwnsPayloadAndPublishesPlan');expectedMain=11},
    [ordered]@{path='./internal/sceneimport';families=@();exact=@('TestR13PureEffectsEmitterTexturesRuntimeSourceAndMeshReplacement','TestR13ShoreColdZeroVariantsDryFailureAndOriginalGlobals','TestR13TrustedProfilesAndActualNeededShoreFamilies','TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures','TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog','TestR3SceneImportModelSamplingIdentityCoversWrapAndEveryMip','TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct','TestR5SceneImportWaterColdRowsFieldsAndGlobalColor','TestR5SceneImportWaterNoWaterAndExactShaFallback','TestR8SceneImportHeightFullHaloAndResourceReadiness','TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan','TestR11SceneImportRampPolicyKeepsNativeMixedContext','TestR8SceneImportBlightRulesRealSourcesAndIdentity');expectedMain=13}
  )
  $declaredRelatedMain=0;foreach($entry in $plans){$declaredRelatedMain+=$entry.expectedMain}
  if($plans.Count -ne 7 -or $declaredRelatedMain -ne 79){throw 'R13冻结相关集合不是七包79主'}
  $gpuName='TestR13PRE2ActualVulkanSourcesMaterialsAndFlights'
  $ctx.Environment.TERRAIN_V3_GPU_TEST='0'
  if($runMode -ceq 'gpu'){
    $plans=@([ordered]@{path='./internal/render';families=@();exact=@($gpuName);expectedMain=1})
    $fixtureDir=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R13_PRE2_FIXTURE_DIR','Process')
    $oracleSHA=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R13_PRE2_ORACLE_SHA256','Process')
    if(!$fixtureDir -or ![IO.Path]::IsPathFullyQualified($fixtureDir) -or $oracleSHA -cnotmatch '^[0-9a-f]{64}$'){throw 'R13 GPU缺根事前冻结独立oracle绝对目录与SHA'}
    $fixtureDir=[IO.Path]::GetFullPath($fixtureDir);Assert-V3ChildPath $fixtureDir (Join-Path $project 'bin/0.14.0')
    $oraclePath=Join-Path $fixtureDir 'r13-pre2-oracle-r0.json'
    if((Get-V3SHA $oraclePath) -cne $oracleSHA){throw 'R13独立oracle字节身份不符'}
    $oracle=Get-Content -LiteralPath $oraclePath -Raw -Encoding UTF8|ConvertFrom-Json
    if($oracle.Schema -ne 1 -or @($oracle.Assets).Count -ne 7 -or @($oracle.Controls).Count -ne 9 -or $oracle.NativeReferenceSHA256 -cne 'f99364090140cf32a648c931a9fbb53ef8e92f17be3a43007090977cadb009d8'){throw 'R13独立oracle内容schema不符'}
    $oracleFiles=@([ordered]@{path=$oraclePath;root=$fixtureDir;sha256=$oracleSHA})
    foreach($a in $oracle.Assets){if([IO.Path]::GetFileName([string]$a.File) -cne $a.File){throw 'R13手写MDX路径非直接文件'};$oracleFiles+=[ordered]@{path=(Join-Path $fixtureDir $a.File);root=$fixtureDir;sha256=$a.SHA256}}
    $oracleFiles+=[ordered]@{path=$oracle.MapPath;root=(Join-Path $project 'bin/0.14.0');sha256=$oracle.MapSHA256}
    $oracleFiles+=[ordered]@{path=$oracle.TerrainFixture;root=(Join-Path $project 'bin/0.14.0');sha256=$oracle.TerrainFixtureSHA256}
    foreach($f in $oracleFiles){Assert-V3ChildPath $f.path $f.root;$item=Get-Item -LiteralPath $f.path -Force;if($item.PSIsContainer -or $item.Length -gt 16777216 -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $f.sha256 -cnotmatch '^[0-9a-f]{64}$' -or (Get-V3SHA $f.path) -cne $f.sha256){throw 'R13 GPU事前独立输入身份/类型/长度不符'}}
    $output=Join-Path $project ('bin/0.14.0/verification/'+$run);New-V3RunDirectory $output (Join-Path $project 'bin/0.14.0')
    $summary['independentGPUInputs']=$oracleFiles;$summary['gpuArtifacts']=$output
    $ctx.Environment.TERRAIN_V3_R13_PRE2_FIXTURE_DIR=$fixtureDir;$ctx.Environment.TERRAIN_V3_R13_PRE2_ORACLE_SHA256=$oracleSHA;$ctx.Environment.TERRAIN_V3_R13_GPU_OUTPUT_DIRECTORY=$output
    $ctx.Environment.TERRAIN_V3_GPU_TEST='1'
  }
  $expected=@{};$requiredPackages=@{};$commands=@();$allLines=[Collections.Generic.List[string]]::new();$allErrors=[Collections.Generic.List[string]]::new();$runs=@();$runIndex=0
  # 每个包单独的-run，不能用另一个包同名前缀通过来掩盖遗漏。
  foreach($plan in $plans){
    $packageName='terrainstudiokaijuv3/'+$plan.path.Substring(2)
    $requiredPackages[$packageName]=$true
    $patterns=@($plan.families|ForEach-Object {[regex]::Escape($_)+'.*'})+@($plan.exact|ForEach-Object {[regex]::Escape($_)})
    $selector='^('+($patterns -join '|')+')$'
    $declared=[Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    $packageDirectory=Join-Path $project $plan.path.Substring(2)
    foreach($file in Get-ChildItem -LiteralPath $packageDirectory -Filter '*_test.go' -File){
      foreach($match in [regex]::Matches([IO.File]::ReadAllText($file.FullName),'(?m)^func\s+(Test[A-Za-z0-9_]+)\s*\(')){
        $name=$match.Groups[1].Value
        if($name -cmatch $selector -and !$declared.Add($name)){throw ('选入的主合同声明重复：'+$packageName+':'+$name)}
      }
    }
    foreach($prefix in $plan.families){if(!@($declared|Where-Object {$_.StartsWith($prefix,[StringComparison]::Ordinal)}).Count){throw ('选择器没有源声明：'+$packageName+':'+$prefix)}}
    foreach($name in $plan.exact){if(!$declared.Contains($name)){throw ('直接合同源声明缺失：'+$packageName+':'+$name)}}
    if($declared.Count -ne $plan.expectedMain){throw ('精确主合同数与冻结计划不符：'+$packageName+':'+$declared.Count+'/'+$plan.expectedMain)}
    foreach($name in $declared){$expected[$packageName+':'+$name]=$true}
    $arguments=@('test','-json','-count=1','-timeout=15m');if($runMode -ceq 'race'){$arguments+='-race'}
    $arguments+=@('-run',$selector,$plan.path)
    $command=[ordered]@{package=$packageName;path=$plan.path;selector=$selector;expectedTests=@($declared|Sort-Object);executable=$ctx.Go;arguments=$arguments;gpuEnvironment=$ctx.Environment.TERRAIN_V3_GPU_TEST}
    $commands+=$command;$summary['commands']=$commands
    $phase='相关Go合同 '+$plan.path;$runIndex++
    $result=Invoke-V3Process $ctx $ctx.Go $arguments ('go-test-'+$runIndex.ToString('D2')+'-'+(Split-Path -Leaf $plan.path))
    $runs+=$result
    $allLines.Add([IO.File]::ReadAllText($result.stdoutPath));$allErrors.Add([IO.File]::ReadAllText($result.stderrPath))
  }
  $stdout=Join-Path $record 'go-test.stdout.log';$stderr=Join-Path $record 'go-test.stderr.log'
  Write-V3NewText $stdout ([string]::Join('', $allLines));Write-V3NewText $stderr ([string]::Join('', $allErrors))
  $summary['packages']=@($plans|ForEach-Object {$_.path});$summary['runs']=$runs
  $summary['stdout']=[ordered]@{path=$stdout;sha256=Get-V3SHA $stdout};$summary['stderr']=[ordered]@{path=$stderr;sha256=Get-V3SHA $stderr}
  $phase='实际日志归纳'
  $main=[ordered]@{pass=0;fail=0;skip=0};$sub=[ordered]@{pass=0;fail=0;skip=0};$packages=[ordered]@{pass=0;fail=0;skip=0}
  $mainResults=@{};$packageResults=@{};$skips=@();$failures=@();$coverageErrors=@()
  foreach($line in [IO.File]::ReadLines($stdout)){
    if(!$line.Trim().Length){continue};$event=$line|ConvertFrom-Json -ErrorAction Stop
    if($event.Action -notin @('pass','fail','skip')){continue}
    if($event.PSObject.Properties['Test'] -and $event.Test){
      if($event.Test.Contains('/')){$sub[$event.Action]++}else{
        $main[$event.Action]++;$key=$event.Package+':'+$event.Test
        if($mainResults.ContainsKey($key)){$coverageErrors+='重复主合同结束事件：'+$key}else{$mainResults[$key]=$event.Action}
        if(!$expected.ContainsKey($key)){$coverageErrors+='出现未选主合同：'+$key}
      }
      if($event.Action -ceq 'skip'){$skips+=[ordered]@{package=$event.Package;test=$event.Test}}
      if($event.Action -ceq 'fail'){$failures+=[ordered]@{package=$event.Package;test=$event.Test}}
    }else{
      $packages[$event.Action]++
      if($packageResults.ContainsKey($event.Package)){$coverageErrors+='重复包结束事件：'+$event.Package}else{$packageResults[$event.Package]=$event.Action}
      if(!$requiredPackages.ContainsKey($event.Package)){$coverageErrors+='出现未选包：'+$event.Package}
    }
  }
  $coverage=@()
  foreach($key in $expected.Keys){
    $actual=$null;if($mainResults.ContainsKey($key)){$actual=$mainResults[$key]}
    $coverage+=[ordered]@{test=$key;actual=$actual}
    if($actual -cne 'pass'){$coverageErrors+='所选主合同未实际通过：'+$key}
  }
  foreach($name in $requiredPackages.Keys){if(!$packageResults.ContainsKey($name) -or $packageResults[$name] -cne 'pass'){$coverageErrors+='缺少实际成功包：'+$name}}
  $summary['counts']=[ordered]@{main=$main;sub=$sub;packages=$packages;expectedMain=$expected.Count}
  $summary['coverage']=$coverage;$summary['coverageErrors']=$coverageErrors;$summary['skips']=$skips;$summary['failures']=$failures;$summary['allowedConditionalSkips']=@()
  $gpuCandidate=$runMode -ceq 'gpu' -and $main.pass -eq 1 -and $main.fail -eq 0 -and $main.skip -eq 0 -and $sub.skip -eq 0 -and $mainResults['terrainstudiokaijuv3/internal/render:'+$gpuName] -ceq 'pass'
  $phase='前后来源守卫';$afterGit=Get-V3GitState $ctx 'after';$afterFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-after.json') ($afterFiles|ConvertTo-Json -Depth 5)
  $preserved=($beforeGit|ConvertTo-Json -Compress) -ceq ($afterGit|ConvertTo-Json -Compress) -and (Get-V3Fingerprint $beforeFiles) -ceq (Get-V3Fingerprint $afterFiles)
  $summary.source['after']=$afterGit;$summary.source.preserved=$preserved
  if(!$preserved){throw '实际源码或依赖身份漂移，不能接受本次结果'}
  # 来源复核完成后切回实际合同阶段；编译失败不能被记成来源守卫失败。
  $phase='相关Go合同编译或执行结果'
  $failedCommands=@(for($i=0;$i -lt $runs.Count;$i++){if($runs[$i].exitCode -ne 0){[ordered]@{package=$commands[$i].package;selector=$commands[$i].selector;exitCode=$runs[$i].exitCode;stdoutPath=$runs[$i].stdoutPath;stderrPath=$runs[$i].stderrPath}}})
  $summary['failedCommands']=$failedCommands
  if($failedCommands.Count -or $main.fail -ne 0 -or $sub.fail -ne 0 -or $packages.fail -ne 0){throw '相关Go合同编译或执行失败，保留各包非零退出、原始日志与结束计数'}
  $phase='逐包逐主合同覆盖与零skip'
  if($coverageErrors.Count -or $main.pass -ne $expected.Count -or $packages.pass -ne $plans.Count -or $main.skip -ne 0 -or $sub.skip -ne 0 -or $packages.skip -ne 0){throw '逐包/逐主合同覆盖或零skip守卫不符'}
  if($runMode -ceq 'gpu'){foreach($f in $oracleFiles){if((Get-V3SHA $f.path) -cne $f.sha256){throw 'R13 GPU结束后事前独立输入漂移'}}}
  $summary.actualGPUExecuted=$runMode -ceq 'gpu' -and $gpuCandidate -and $preserved -and $failedCommands.Count -eq 0 -and $packages.pass -eq 1 -and $packages.fail -eq 0 -and $packages.skip -eq 0
  if($runMode -ceq 'gpu' -and !$summary.actualGPUExecuted){throw 'R13实际Vulkan门没有完整执行通过'}
  $summary.ready=$true;$summary.exitCode=0
}catch{$failure=$_;$summary.ready=$false;$summary.exitCode=1;$summary['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally{$summary['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'summary.json') ($summary|ConvertTo-Json -Depth 14)}
$summary|ConvertTo-Json -Depth 14
if($failure){throw $failure}
