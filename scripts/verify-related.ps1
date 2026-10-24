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
if(!$run){$run='r11-related-'+$runMode+'-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'-'+[guid]::NewGuid().ToString('N').Substring(0,8)}
if($run -notmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$'){throw 'RunName仅允许有界ASCII字母、数字、点、下划线和连字符'}
$record=$verificationInput.RecordDirectory;if(!$record){$record=Join-Path $project ('tmp/verification/'+$run)}
$record=[IO.Path]::GetFullPath($record,$project);New-V3RunDirectory $record (Join-Path $project 'tmp')
$summary=[ordered]@{ready=$false;version='0.12.0';mode=$runMode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;actualGPUExecuted=$false;limitations=@('仅R11完整坡道及直接影响的精确九包142主（32新110直接旧）；不扩整仓或旧大GPU矩阵','CPU/race与唯一实际Vulkan主分开，零skip且真实非零退出必须失败','原作者/已执行/待办分层；唯一GPU二十四完成事件含二十图像复制和四无图提交；独立像素先审，HTTP/MCP与保存另由根验收')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $verificationInput.GoPath $verificationInput.CCPath $verificationInput.CXXPath $verificationInput.WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';if($verificationInput.ExpectedSourceSHA -and $beforeGit.head -cne $verificationInput.ExpectedSourceSHA){throw '当前HEAD不是指定验证来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $summary['source']=[ordered]@{sha=$beforeGit.head;before=$beforeGit;fingerprint=Get-V3Fingerprint $beforeFiles;preserved=$false}
  $summary['tools']=[ordered]@{go=$ctx.Go;goSHA256=Get-V3SHA $ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX};$summary['childEnvironment']=$ctx.GoEnvironment
  # 根审定R11精确九包142主逐名嵌入；32新110直接旧，不依赖tmp计划作运行输入。
  $plans=@(
    [ordered]@{path='./internal/app';families=@();exact=@('TestR10ControllerTopologyBackpressureBeforeRandomAndCandidate','TestR10ControllerTopologyCatalogSnapshotIsBoundedAndOwned','TestR10ControllerTopologyPickingPublishesOnlyAcceptedVersion','TestR10ControllerTopologyRecoveryKeepsMixedSameRevisionTail','TestR10ControllerTopologyRecoveryRejectsCatalogOrPlanBoundaryDrift','TestR10ControllerTopologyRuntimeNoopJobsNeedFreshFrames','TestR10ControllerTopologySevenByteBridgeAndPlanOwnership','TestR10ControllerTopologySurfaceLeavesActivateRetireLocally','TestR11ControllerRampDiscoveryIsBoundedAndOwned','TestR11ControllerRampPaletteOnlyKeepsExecutedCaches','TestR11ControllerRampQueueBridgeAndAcceptedPublication','TestR11ControllerRampRecoveryKeepsCompleteTailAndCapability','TestR11ControllerRampScheduleOwnerInputAndScopeQueue','TestR11ControllerRampScopePendingDoesNotAdvanceReadyState','TestR2ControllerFirstGPUFailureRetainsRealBaseWithoutChangingOldDocument','TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta','TestR2ControllerRecoveryBlockedPhaseSurvivesNoopAndPreservesFailedJobs','TestR2ControllerRecoveryKeepsWarmSaturationAndRetriesWholeTail','TestR2ControllerRecoveryRejectsMissingForeignOrRepeatedTail','TestR2ControllerRecoveryWaitersExitOnFailureSwitchCancelAndClose','TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall','TestR3ControllerFrameGoalsBindSimulationAndFreshSample','TestR3ControllerModelRecoveryPreservesClockAndWholeTail','TestR3ControllerNativeCameraCarriesOriginalAxes','TestR3ControllerNoFrameAndFailedSampleRequestBoundedOwnerIdle','TestR3ControllerPlaybackPreparedEndpointIsNotPresentation','TestR5ControllerWaterRejectedStepDoesNotCommitOrTruncate','TestR5ControllerWaterSnapshotsSeparateAcceptedPreparedAndOwnedCopies','TestR6ControllerTerrainKindsMapActualSevenByteProof','TestR6ControllerToolEligibilitySeparatesHeightAndMaterial');expectedMain=30},
    [ordered]@{path='./internal/editdoc';families=@();exact=@('TestR10CliffFiveOperationsAndSharedRandom','TestR10CliffIndependentSevenByteReference','TestR10CliffRecursiveAndHeightTailReference','TestR10CliffStrokeAtomicLimitsAndHistory','TestR10CliffSupportDomainAndNativeTail','TestR10CliffWholeArchivePathingSaveAndReopen','TestR10TerrainPlanBindingAndAuthorAhead','TestR10TerrainPlanNoopMaintenanceAndHistory','TestR11RampAdmissionRollbackAndSharedRandom','TestR11RampArchivePathingSaveAndReopen','TestR11RampMixedNeighborhoodAndMaintenance','TestR11RampNativeDirectionsAndCompleteSevenByteReference','TestR11RampPaletteAppendStickyHistoryAndFullHeader','TestR11RampPaletteOnlyEndCancelPreservesHistory','TestR11TerrainScheduleColdScopeOrderAndPNStages','TestR2PathingArchiveWholeGridPreservesUnknown','TestR2PathingFullTerrainColdReference','TestR2PathingSaveFailureAndStickyAuthorNetZero','TestR2PathingSaveTouchedCheckpointAndSecondSave','TestR2PathingSelectorsAndPackedReference','TestR2TextureAtomicPolicyBudgetRetryAndHistory','TestR2TextureFullChunkTailAndPaletteGate','TestR2TextureHalfOpenWeightedSelection','TestR2TextureIndependentPointReference','TestR6DryCliffRampHeightPathingHotReference','TestR8BlightIndependentSetClearReference','TestR8BlightOrderEligibilityAndBoundedPatch','TestR8BlightRandomTransactionAndDualDocument','TestR8BlightRulesFullPaletteAndDCT','TestR8BlightStrokeHistoryAndBudget','TestR9SpecialArchiveSaveAndReopen','TestResidentCloseWaitsForSave','TestResidentSaveBusyReadersAndCheckpoint','TestResidentSaveFailuresAndProtectedIdentity');expectedMain=34},
    [ordered]@{path='./internal/observe';families=@();exact=@('TestR10MCPDiscoveryAndTerrainCommandsUseRealQueue','TestR10MCPStrictEnvelopeSessionAndBoundedResults','TestR10ObserveTopologyBrushIngressAndDiscovery','TestR10ObserveTopologyStrictBodiesAndPublicDeltaOwnership','TestR11MCPRampDiscoveryAndCommandsUseRealQueue','TestR11ObserveRampStrictBodiesAndCAS');expectedMain=6},
    [ordered]@{path='./internal/render';families=@();exact=@('TestR10TerrainTopologyCheckpointTailAndCatalog','TestR10TerrainTopologyFailureAtomicityAndFlights','TestR10TerrainTopologyGrowthBudgetAndLocality','TestR10TerrainTopologyKindPlanAndDomain','TestR10TerrainTopologyPublicationAndNativeRebuild','TestR11TerrainPaletteAppendResourcesAndPureChange','TestR11TerrainRampCheckpointPaletteAndScheduleTail','TestR11TerrainRampFailureAtomicityAndFlights','TestR11TerrainRampGeometryAndRawFPublication','TestR11TerrainRampJointWaterBlightSpecialConsumers','TestR11TerrainScheduleCameraBindingAndTickIdentity','TestR11TerrainScheduleOldNeighborSeamAndPending','TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle','TestR11TerrainScheduleScopeRaceAndReplay','TestR3RendererRecoveryCheckpointAndOrderedTail','TestR3RendererRecoveryColdBaseCatalogAndOwnership','TestR5WaterAliasInvalidationAndLocalBounds','TestR5WaterAtomicFrameAndOwnership','TestR5WaterCompletionCaptureAndRecovery','TestR5WaterGeometryCornersGroundAndLocalPatch','TestR6CliffAtomicFrameScopeAndCache','TestR6CliffColdHotGeometryAndLocalClosure','TestR6CliffJointApplyFailureAndRetry','TestR6CliffNativeDrawOrderMaterialAndSampling','TestR6CliffNativeVisitsReverseAliasesAndFullChunk','TestR6CliffOldPacketsFlightsAndRecovery','TestR6TerrainHeightKindAndQualification','TestR6TerrainSpatialLayoutGroundWaterShadeObjects','TestR9SpecialCheckpointTailAndCatalogIdentity','TestR9SpecialRenderAllGEOSLayersAndOrder','TestR9SpecialSparseDeltaCandidateAndFlightLifetime');expectedMain=31},
    [ordered]@{path='./internal/sceneimport';families=@();exact=@('TestR10SceneImportTopologyCatalogCoversFiniteDomainAndFullN','TestR10SceneImportTopologyCatalogStableAcrossSelectionAndRuntime','TestR10SceneImportTopologyColdBindingAndHeatHaveNoResourceIO','TestR10SceneImportTopologyOptionalBundlePreservesPreviewAndBudget','TestR10SceneImportTopologyPolicyReadsWholeAuthorPlan','TestR10SceneImportTopologyProbeAndSourceStagesStaySeparate','TestR10SceneImportTopologySpecialRuntimePreservationIsNative','TestR11SceneImportRampCatalogWholeDomain','TestR11SceneImportRampMaterialUniverseSourcesAndBudget','TestR11SceneImportRampPolicyKeepsNativeMixedContext','TestR2SceneImportBoundsUseOriginalBranchAndWaterUnits','TestR2SceneImportColdRulesCoverFullPaletteAndNonDrawableShadows','TestR2SceneImportTextureWeightsAndPolicyDoNotWeakenOtherConsumers');expectedMain=13},
    [ordered]@{path='./internal/war3/blight';families=@();exact=@('TestR10BlightTopologyEmptyAndSparseReference','TestR10BlightTopologyIdentityCOWAndFailure','TestR11RampBlightFourNeighborNativeReference','TestR7BlightChunkOrderAndGeometryReference','TestR7BlightIndependentCellPublicationReference');expectedMain=5},
    [ordered]@{path='./internal/war3/cliff';families=@();exact=@('TestR10TopologyCOWDependenciesRuntimeGroundAndLimits','TestR10TopologyCatalogDomainAndNativePresence','TestR10TopologyColdRebuildAndPublicationReference','TestR10TopologyStateChainNoopAndCheckpoint','TestR11RampCatalogAllPatternsAndDynamicSelection','TestR11RampPaletteEpochAndDeferredFallbackReference','TestR11RampSpecialGroundStageIndependentBits','TestR11RampTopologyDependenciesSurfaceAndCOW','TestR6CliffHeightCOWFailureAndCheckpoint','TestR6CliffHeightColdHotReadPlanReference','TestR6CliffHeightMaterialAndStampCompatibility','TestR6CliffHeightNativeAndValueReverseReference','TestR6CliffHeightWholeChunkNormalReference','TestR6CliffSelectionReference','TestR6GroundSurfaceNormalReference','TestR9SpecialBaseGroundAndColdHotReference','TestR9SpecialHeightDependenciesCOWAndRestore','TestR9SpecialSeamOriginLocatorReference');expectedMain=18},
    [ordered]@{path='./internal/war3/kkwerand';families=@();exact=@('TestR8ProcessRandomCandidateCommitAbortAndSharing','TestR8ProcessRandomConcurrentTransactions');expectedMain=2},
    [ordered]@{path='./internal/war3/water';families=@();exact=@('TestR5WaterGroundLow18NestedOrientation','TestR5WaterGroundRampOrientationLeaf','TestR5WaterGroundRampReferenceAndBorders');expectedMain=3}
  )
  $declaredRelatedMain=0;foreach($entry in $plans){$declaredRelatedMain+=$entry.expectedMain}
  if($plans.Count -ne 9 -or $declaredRelatedMain -ne 142){throw 'R11冻结相关集合不是九包142主'}
  $gpuName='TestR11TerrainRampActualVulkanGeometryPaletteScheduleAndLifetime'
  $ctx.Environment.TERRAIN_V3_GPU_TEST='0'
  if($runMode -ceq 'gpu'){
    $plans=@([ordered]@{path='./internal/render';families=@();exact=@($gpuName);expectedMain=1})
    # 输入必须先由独立工具生成，再由根按实际字节冻结；本入口绝不生成或补golden。
    $fixtureDir=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R11_FIXTURE_DIR','Process')
    $pixelDir=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R11_PIXEL_DIR','Process')
    $nativeSHA=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R11_NATIVE_SHA256','Process')
    $pixelSHA=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R11_PIXEL_SHA256','Process')
    $visibilitySHA=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R11_VISIBILITY_SHA256','Process')
    if(!$fixtureDir -or ![IO.Path]::IsPathFullyQualified($fixtureDir) -or !$pixelDir -or ![IO.Path]::IsPathFullyQualified($pixelDir) -or $nativeSHA -cnotmatch '^[0-9a-f]{64}$' -or $pixelSHA -cnotmatch '^[0-9a-f]{64}$' -or $visibilitySHA -cnotmatch '^[0-9a-f]{64}$'){throw 'R11 GPU缺事前冻结原模型/新像素/可见性路径和三个实际SHA环境值'}
    $fixtureDir=[IO.Path]::GetFullPath($fixtureDir);Assert-V3ChildPath $fixtureDir (Join-Path $project 'bin/0.12.0')
    $pixelDir=[IO.Path]::GetFullPath($pixelDir);Assert-V3ChildPath $pixelDir (Join-Path $project 'bin/0.12.0')
    $oracleFiles=@([ordered]@{path=(Join-Path $fixtureDir 'gpu-native-model-sources-r0.json');root=$fixtureDir;sha256=$nativeSHA},[ordered]@{path=(Join-Path $pixelDir 'gpu-pixel-oracle-r1.json');root=$pixelDir;sha256=$pixelSHA},[ordered]@{path=(Join-Path $pixelDir 'visibility-proof-r1.json');root=$pixelDir;sha256=$visibilitySHA})
    foreach($f in $oracleFiles){Assert-V3ChildPath $f.path $f.root;$item=Get-Item -LiteralPath $f.path -Force;if($item.PSIsContainer -or $item.Length -gt 33554432 -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -or (Get-V3SHA $f.path) -cne $f.sha256){throw 'R11 GPU事前oracle身份/类型/长度不符'}}
    $summary['independentGPUInputs']=$oracleFiles
    $ctx.Environment.TERRAIN_V3_R11_FIXTURE_DIR=$fixtureDir;$ctx.Environment.TERRAIN_V3_R11_NATIVE_SHA256=$nativeSHA;$ctx.Environment.TERRAIN_V3_R11_PIXEL_DIR=$pixelDir;$ctx.Environment.TERRAIN_V3_R11_PIXEL_SHA256=$pixelSHA;$ctx.Environment.TERRAIN_V3_R11_VISIBILITY_SHA256=$visibilitySHA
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
  if($runMode -ceq 'gpu'){foreach($f in $oracleFiles){if((Get-V3SHA $f.path) -cne $f.sha256){throw 'R11 GPU结束后事前独立输入漂移'}}}
  $summary.actualGPUExecuted=$runMode -ceq 'gpu' -and $gpuCandidate -and $preserved -and $failedCommands.Count -eq 0 -and $packages.pass -eq 1 -and $packages.fail -eq 0 -and $packages.skip -eq 0
  if($runMode -ceq 'gpu' -and !$summary.actualGPUExecuted){throw 'R11实际Vulkan门没有完整执行通过'}
  $summary.ready=$true;$summary.exitCode=0
}catch{$failure=$_;$summary.ready=$false;$summary.exitCode=1;$summary['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally{$summary['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'summary.json') ($summary|ConvertTo-Json -Depth 14)}
$summary|ConvertTo-Json -Depth 14
if($failure){throw $failure}
