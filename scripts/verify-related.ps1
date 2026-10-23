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
if(!$run){$run='r6-related-'+$runMode+'-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'-'+[guid]::NewGuid().ToString('N').Substring(0,8)}
if($run -notmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$'){throw 'RunName仅允许有界ASCII字母、数字、点、下划线和连字符'}
$record=$verificationInput.RecordDirectory;if(!$record){$record=Join-Path $project ('tmp/verification/'+$run)}
$record=[IO.Path]::GetFullPath($record,$project);New-V3RunDirectory $record (Join-Path $project 'tmp')
$summary=[ordered]@{ready=$false;version='0.7.0';mode=$runMode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;actualGPUExecuted=$false;limitations=@('仅R6普通崖坡和直接影响的精确9包158主；不跑无关phase/LUT、nativehost或FPS','CPU/race与唯一实际Vulkan主分开，零skip且真实非零退出必须失败','原生依据与V3/profile裁决逐域登记，DNC不冒完整局部光池；真实窗口/保存另由根验收')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $verificationInput.GoPath $verificationInput.CCPath $verificationInput.CXXPath $verificationInput.WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';if($verificationInput.ExpectedSourceSHA -and $beforeGit.head -cne $verificationInput.ExpectedSourceSHA){throw '当前HEAD不是指定验证来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $summary['source']=[ordered]@{sha=$beforeGit.head;before=$beforeGit;fingerprint=Get-V3Fingerprint $beforeFiles;preserved=$false}
  $summary['tools']=[ordered]@{go=$ctx.Go;goSHA256=Get-V3SHA $ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX};$summary['childEnvironment']=$ctx.GoEnvironment
  $plans=@(
    [ordered]@{path='./internal/war3/cliff';families=@();exact=@('TestR6PackedGridWriterReference','TestR6GroundSurfaceNormalReference','TestR6GroundPublicationReference','TestR6AuthorBrushSurfaceReference','TestR6CliffSelectionReference','TestR6CliffSelectionPresenceMachine','TestR6CliffSourceBindingIdentity','TestR6CliffColdMatrixReference','TestR6CliffColdSeamAndMergeReference','TestR6CliffHeightNativeAndValueReverseReference','TestR6CliffHeightColdHotReadPlanReference','TestR6CliffHeightWholeChunkNormalReference','TestR6CliffHeightCOWFailureAndCheckpoint','TestR6CliffHeightMaterialAndStampCompatibility','TestR6CliffDebugNormalLineReference','TestR6CliffGroundAndNodeReceiverReference','TestR6CliffCapacityBeforeAllocation');expectedMain=17},
    [ordered]@{path='./internal/war3/mdx';families=@();exact=@('TestR6TerrainSourceKeepsRawGeosetsAndLayers','TestR6TerrainSourceNormalFaultAndClassicIsolation','TestR6TerrainSourceFormatAndBudget','TestR3ClassicDefinitionColdOwnershipAndAllLayers','TestR3ClassicDefinitionBinarySourceOwnership','TestR3ClassicDefinitionMDLAndLegacyReadAPI','TestR3ClassicDefinitionRejectsBadBindingsAndClassifiesUnsupported','TestR3ClassicDefinitionGNDX255AndAllGroups','TestR3ClassicDefinitionGroupBoundsAndSourceNormalSafety');expectedMain=9},
    [ordered]@{path='./internal/war3/water';families=@();exact=@('TestR6GroundCliffBridgeKeepsFrozenReadDomains','TestR5WaterGroundStaticAndStrictWet','TestR5WaterGroundRampReferenceAndBorders','TestR5WaterGroundRampOrientationLeaf','TestR5WaterGroundPatchFreezeAndInputFailures','TestR5WaterGroundLow18Coordinates','TestR5WaterGroundLow18NestedOrientation');expectedMain=7},
    [ordered]@{path='./internal/editdoc';families=@();exact=@('TestR6OriginalMemberPresenceIsReadOnly','TestR6DryCliffRampHeightPathingHotReference');expectedMain=2},
    [ordered]@{path='./internal/observe';families=@();exact=@('TestR6CliffPNGReceiptUsesCompletedHashes','TestR5WaterPNGReceiptUsesCompletedHash','TestObservePNGHTTPFileAndLease');expectedMain=3},
    [ordered]@{path='./internal/gamedata';families=@();exact=@('TestR6GameDataPresenceKeepsArchiveOrderAndErrors');expectedMain=1},
    [ordered]@{path='./internal/sceneimport';families=@();exact=@('TestR6SceneImportCliffRowsPreservePaletteAndTypedFields','TestR6SceneImportCliffDirectoryStemsAndUnresolvedLocalization','TestR6SceneImportCliffProbesPreservePresenceOrderAndHoles','TestR6SceneImportCliffSelectedBodyKeepsFormatAndBadRead','TestR6SceneImportCliffMDLDispatchUsesInitialMagicWithoutParseFallback','TestR6SceneImportCliffSpecialOverlayKeepsRawRecordsAndKnownFootprints','TestR6SceneImportCliffRawSourcesKeepAllStaticLayers','TestR6SceneImportCliffTextureProfilesAndStockRemainDistinct','TestR6SceneImportCliffTextureConstructionAndPostDecodeStayDistinct','TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole','TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister','TestR6SceneImportCliffNextResourceOverBudgetIsAtomic','TestR6SceneImportCliffErrorsKeepTypedSourceChain','TestR6SceneImportCliffHeightPolicyKeepsMaterialAndUnsafeConsumersBlocked','TestSceneImportNativeGroundSelectionAndSamplerIdentity','TestSceneImportNativeGroundTGAUsesOriginalSizeAndFormatOrder','TestSceneImportPolicyHolderAndPartialCoverageAreHonest','TestSceneImportPlacementEligibilityDoesNotTreatUnknownAsNone','TestSceneImportShadowPolicyBoundsUseActualBitmapAnchor','TestR2SceneImportTextureWeightsAndPolicyDoNotWeakenOtherConsumers','TestR2SceneImportColdRulesCoverFullPaletteAndNonDrawableShadows','TestR2SceneImportFootprintFormatAndMapReadFailuresStayDistinct','TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog','TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct','TestR3SceneImportTextMDLFallbackKeepsActualFormat','TestR5SceneImportWaterHeightGateKeepsActualUnsupportedConsumers');expectedMain=26},
    [ordered]@{path='./internal/app';families=@();exact=@('TestR6ControllerTerrainKindsMapActualSevenByteProof','TestR6ControllerToolEligibilitySeparatesHeightAndMaterial','TestR6ControllerTerrainSpacesKeepPickingAndAuthorBrushDistinct','TestR6ControllerSurfaceIndexUpdatesOnlyActualTouchedBounds','TestR6ControllerCliffRecoveryPreservesHotStateAndWholeTail','TestR6ControllerCliffRecoveryRejectsCatalogOrCheckpointDrift','TestR6ControllerCliffInitialGPUFailureKeepsRealColdBase','TestControllerHeightPreservesReservedBits','TestControllerExpiredRecoverDoesNotCloseCurrentDocument','TestControllerHeightBrushUsesClosedPointBounds','TestControllerPickingUsesActualTrianglesAndRawHeight','TestControllerTerrainAndObjectBridgeIsComplete','TestControllerPresentationNeedsFreshCompleteIdentity','TestControllerGUIStampBindsActualSerialState','TestControllerBrushPayloadOwnershipAndOpenOrdering','TestControllerPointerQueueKeepsStampBeforeNormalEnd','TestControllerPointerRealCancelKeepsQueuedEditsAndRejectsLateEnd','TestR2ControllerOrderedObjectEventsAndZOnlyShadowChange','TestR2ControllerTexturePatchPreservesOpaqueBitsAndCPUPathingDomain','TestR2ControllerTexturePayloadAndPathingResultsOwnTheirBodies','TestR2ControllerTextureSelectionKeepsBrushAndRejectsOutOfPalette','TestR2ControllerRecoveryKeepsWarmSaturationAndRetriesWholeTail','TestR2ControllerRecoveryRetainsAuthoritativeRuntimeAngle','TestR2ControllerRecoveryRejectsMissingForeignOrRepeatedTail','TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta','TestR2ControllerRecoveryWaitersExitOnFailureSwitchCancelAndClose','TestR2ControllerFirstGPUFailureRetainsRealBaseWithoutChangingOldDocument','TestR2ControllerRecoveryBlockedPhaseSurvivesNoopAndPreservesFailedJobs','TestR3ControllerModelRecoveryPreservesClockAndWholeTail','TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall','TestR5ControllerWaterRecoveryKeepsAcceptedPhaseAndWholeAuthorTail','TestR5ControllerWaterRecoveryRejectsChangedCatalogAndRejectedStep','TestR5ControllerWaterInitialGPUFailureKeepsRealColdBase','TestR5ControllerWaterPauseSpeedSeekAndSuspendKeepIndependentPhase','TestR5ControllerWaterJointFailureRetainsAcceptedPhaseWithoutReceipt','TestR5ControllerWaterColdInstallAndRecoveryTimeAreNotAnimationDelta','TestControllerFrameRecoveryPreservesAuthorFailureAndRawHistory','TestControllerNavigationStableViewAllowsStrictFrameRecovery');expectedMain=38},
    [ordered]@{path='./internal/render';families=@();exact=@('TestR6CliffStaticSourceLayersPrimitivesAndReplacement','TestR6CliffNativeDrawOrderMaterialAndSampling','TestR6CliffColdHotGeometryAndLocalClosure','TestR6CliffNativeVisitsReverseAliasesAndFullChunk','TestR6CliffJointApplyFailureAndRetry','TestR6CliffAtomicFrameScopeAndCache','TestR6CliffOldPacketsFlightsAndRecovery','TestR6TerrainSpatialLayoutGroundWaterShadeObjects','TestR6TerrainHeightKindAndQualification','TestR6CliffBudgetAndDeclaredResources','TestR6CliffLightingScopeAndNormalLines','TestTerrainFullPalettePreservesUnaddressedEntries','TestTerrainInputErrorsIdentifyField','TestTerrainKKWENormalKernelAndEdges','TestTerrainKKWENormalSignedZeroInstructionOrder','TestTerrainHeightClosureRejectsUnsupportedDomains','TestTerrainSavedSHDReferenceHaloLUTAndSeams','TestTerrainSavedSHDPresenceObjectDomainAndOwnership','TestR2ShadowBitmapDefinitionsProjectionAndOwnership','TestR2ShadowBitmapNativeSaturationEventsAndCold','TestR2ShadowBitmapLocalReferenceAndSeam','TestR2ShadowBitmapFailureFreezeAndRetirement','TestR2ShadowBitmapEventsAndShadowOnlyGuards','TestR2ShadowBitmapLargeMapLocalWork','TestR2ShadowBitmapRecoveryCheckpointAndPendingTail','TestR2ShadowBitmapRecoveryScopeAndBrokenTail','TestR2TerrainMaterialPatchLocalColdConsumerAndUndo','TestR2TerrainMaterialPatchWholeChunkTailAndPalette','TestR2TerrainMaterialPatchGuardsAndAtomicFailure','TestRendererTerrainShadeOrderLocalPublicationAndFailure','TestRendererEnvironmentOwnershipAndFrameIdentity','TestRendererUpdatedWarmObjectsAndSuspension','TestRendererApplyAtomicLocalAndWarmAssets','TestRendererCompletionPresentationAndRevisionIdentity','TestRendererPresentationPendingKeepsFrozenState','TestRendererPresentationRecoveryRetainsAuthorAndDoubleGate','TestRendererPresentationReadinessKeepsRealErrors','TestR3RendererPagesOwnedUniformAndLeaseReuse','TestR3RendererPagesRangesLimitsAndFailedPreparation','TestR3RendererPagesCaptureReservationAndCompleteState','TestR4RendererSnapshotValidationAndAtomicFailure','TestR4RendererSnapshotHashCurrentHeaderAndTime','TestR5WaterDefinitionsProfilesAndOwnership','TestR5WaterGeometryCornersGroundAndLocalPatch','TestR5WaterColorDepthAndMaterial','TestR5WaterActivePredicatesAndCameraMapping','TestR5WaterSharedQueueNativePrefix','TestR5WaterAtomicFrameAndOwnership','TestR5WaterCompletionCaptureAndRecovery','TestR5WaterAliasInvalidationAndLocalBounds','TestTerrainNativeCellsUVAndWinding','TestTerrainOverlayMaskAndHeightBoundary','TestRendererFrustumAndBounds','TestTerrainOriginalUVGoldenAndSampling','TestTerrainIndependentLayerMaterialBoundaries');expectedMain=55}
  )
  $gpuName='TestR6CliffActualVulkanCompositeAndLifetime'
  $ctx.Environment.TERRAIN_V3_GPU_TEST='0'
  if($runMode -ceq 'gpu'){
    $plans=@([ordered]@{path='./internal/render';families=@();exact=@($gpuName);expectedMain=1})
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
  $summary.actualGPUExecuted=$runMode -ceq 'gpu' -and $gpuCandidate -and $preserved -and $failedCommands.Count -eq 0 -and $packages.pass -eq 1 -and $packages.fail -eq 0 -and $packages.skip -eq 0
  if($runMode -ceq 'gpu' -and !$summary.actualGPUExecuted){throw 'R6实际Vulkan门没有完整执行通过'}
  $summary.ready=$true;$summary.exitCode=0
}catch{$failure=$_;$summary.ready=$false;$summary.exitCode=1;$summary['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally{$summary['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'summary.json') ($summary|ConvertTo-Json -Depth 14)}
$summary|ConvertTo-Json -Depth 14
if($failure){throw $failure}
