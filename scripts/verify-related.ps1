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
if(!$run){$run='r16-related-'+$runMode+'-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'-'+[guid]::NewGuid().ToString('N').Substring(0,8)}
if($run -notmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$'){throw 'RunName仅允许有界ASCII字母、数字、点、下划线和连字符'}
$record=$verificationInput.RecordDirectory;if(!$record){$record=Join-Path $project ('tmp/verification/'+$run)}
$record=[IO.Path]::GetFullPath($record,$project);New-V3RunDirectory $record (Join-Path $project 'tmp')
$summary=[ordered]@{ready=$false;version='0.17.0';mode=$runMode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;actualGPUExecuted=$false;limitations=@('仅R16普通模型RIBB及真实共享调用的五包100主（29新71直接旧）；不扩整仓或旧PRE2 GPU矩阵','CPU/race与唯一实际Vulkan主分开，零skip且真实非零退出必须失败','唯一GPU十二独立分支组、五图像复制加一真实提交旧包；HTTP真实客户端及保存新PID另由根验收')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $verificationInput.GoPath $verificationInput.CCPath $verificationInput.CXXPath $verificationInput.WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';if($verificationInput.ExpectedSourceSHA -and $beforeGit.head -cne $verificationInput.ExpectedSourceSHA){throw '当前HEAD不是指定验证来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $summary['source']=[ordered]@{sha=$beforeGit.head;before=$beforeGit;inventoryMode='path-size-lastWriteTimeUtcTicks';preserved=$false}
  $toolFiles=@(foreach($tool in @($ctx.Go,$ctx.Git,$ctx.Compiler.path,$ctx.CXX,$ctx.Windres)|Sort-Object -Unique){Get-V3FileSnapshot $tool})
  $summary['tools']=[ordered]@{go=$ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX;windres=$ctx.Windres;inputs=$toolFiles};$summary['childEnvironment']=$ctx.GoEnvironment
  # R16逐名选入普通模型RIBB及实际共享消费者；不在运行时读取tmp计划。
  $plans=@(
    [ordered]@{path='./internal/war3/mdx';families=@();exact=@('TestR13PRE2BudgetsPrecedeCRTAndWholeCandidateCopies','TestR13PRE2ModelSpaceAndSquirtZeroStageThroughPublicSystem','TestR13PRE2PoolGrowthReservesWholeNewArrays','TestR13PRE2PublicationPostorderAndNativeGlobalSkip','TestR13PRE2PublishDeltaNativeIntegerAndPause','TestR13PRE2TracksTRSPivotAndCurrentDrawWorld','TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior','TestR16PRE2PublicationNodeAuthorityAndLegacyPath','TestR16RibbonBudgetsReserveBeforeClockAndUnionRoots','TestR16RibbonControllerIntegerSequencePauseAndClone','TestR16RibbonDefinitionPureMixedAllLayersAndSourceOwnership','TestR16RibbonDefinitionRejectsBadReferencesAndDependencies','TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2','TestR16RibbonNativeGravityUVAndHighCapacityWORD','TestR16RibbonNativeRingCeilTTLWrapAndBezier','TestR16RibbonNativeTrackPublicationStateGLBSAndKRTX','TestR16RibbonPublicationMutualLoopsPostorderAndTicks','TestR16RibbonRuntimeCloneAbortAndWarmRoots','TestR16RibbonSnapshotPhysicalSlotsKnownAndBorrowing','TestR3ClassicSampleCameraDependencyAndIsolation','TestR3ClassicSampleConcurrentDefinitionAndGlobals','TestR3ClassicSampleHiddenThenVisibleAndOpacity','TestR3ClassicSamplePivotDontInheritAndCameraAnchor','TestR3ClassicSamplePrivateInstancesAndBorrowFailure','TestR3ClassicTextureMatrixCenteredOrderReference','TestR3ClassicTextureMatrixType3CallerIdentityAndDefaults','TestR4ClassicKeyBodyMetadataAndOwnership','TestR4ClassicKeyConsumerClosureAndTXANPresence','TestR4ClassicKeySoundnessAgainstForcedR3','TestR4ClassicKeyValidationOrder','TestR4ClassicKeyWorldCameraAndFloatBits');expectedMain=31},
    [ordered]@{path='./internal/observe';families=@();exact=@('TestObserveCaptureIdentityAndRelease','TestObservePNGHTTPFileAndLease','TestR13PRE2PNGUsesFrozenCompletedHash','TestR16RibbonPNGUsesFrozenCompletedHash');expectedMain=4},
    [ordered]@{path='./internal/render';families=@();exact=@('TestR13PRE2BudgetAndGPUPrepareRetry','TestR13PRE2DerivedRecoveryAndRetirement','TestR13PRE2FlightCopyOnWriteAndReceipt','TestR13PRE2FrameIdentityAndFailureAtomicity','TestR13PRE2LocalDepthHeapAndCommonQueue','TestR13PRE2PureAndMixedSources','TestR14WaterAuthorBudgetIdentityAndCandidateAtomicity','TestR14WaterAuthorCliffPrefixCheckpointTailAndFlights','TestR16RibbonBudgetAndGPUPrepareFailure','TestR16RibbonCommonQueueAcceptanceAndSourceOrdinals','TestR16RibbonFlightsCompletionAndWarmRecovery','TestR16RibbonFrameBundleIdentityAndAtomicity','TestR16RibbonGXMaterialStateAndSourceReplacement','TestR16RibbonPureMixedSourcesAndStaticLayerBindings','TestR16RibbonWorldStripWORDAndConstantColor','TestR3RendererClassicFrozenPacketBody','TestR3RendererClassicPersistentDefinitionAndSourceTokens','TestR3RendererOrderComparatorAndWholeLayerConsumer','TestR3RendererOrderNativeProducerAndDistance','TestR3RendererPagesCaptureReservationAndCompleteState','TestR3RendererPagesOwnedUniformAndLeaseReuse','TestR3RendererPagesRangesLimitsAndFailedPreparation','TestR3RendererRecoveryCheckpointAndOrderedTail','TestR3RendererRecoveryColdBaseCatalogAndOwnership','TestR4RendererSnapshotDependenciesAndRuntimeIdentity','TestR4RendererSnapshotHashCurrentHeaderAndTime','TestR4RendererSnapshotValidationAndAtomicFailure');expectedMain=27},
    [ordered]@{path='./internal/app';families=@();exact=@('TestR11ControllerRampScopePendingDoesNotAdvanceReadyState','TestR13EffectsFIFOSharedProcessSourceOwnersAndAbort','TestR13EffectsIntegerClockPauseWarmAndFrozenInput','TestR13ShoreLocalRebuildPureGeometryAndBudgetRollback','TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery','TestR16ControllerRibbonDOOLifecycleHistoryAndSaveBoundary','TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle','TestR16ControllerRibbonPostorderTickAndMixedPublication','TestR3ControllerClockFractionGlobalWrapAndSaturation','TestR3ControllerClockRealFlagsPauseSpeedAndSuspend','TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall','TestR3ControllerFrameGoalsBindSimulationAndFreshSample','TestR3ControllerModelRecoveryPreservesClockAndWholeTail','TestR3ControllerNoFrameAndFailedSampleRequestBoundedOwnerIdle','TestR3ControllerPlaybackPagesBindImmutableSourceAndOwnCopies','TestR3ControllerPlaybackPreparedEndpointIsNotPresentation','TestR3ControllerPlaybackValidationCASAndOwnedPayload','TestR3ControllerWarmAddAndTransformKeepSparseAnchors','TestR5ControllerWaterPauseSpeedSeekAndSuspendKeepIndependentPhase','TestR9ControllerSpecialFailureKeepsAuthorAndRetry');expectedMain=20},
    [ordered]@{path='./internal/sceneimport';families=@();exact=@('TestR13PureEffectsEmitterTexturesRuntimeSourceAndMeshReplacement','TestR13ShoreColdZeroVariantsDryFailureAndOriginalGlobals','TestR13TrustedProfilesAndActualNeededShoreFamilies','TestR16SceneImportRibbonCreditBeforeReadAndDecode','TestR16SceneImportRibbonLayersReplacementMipsAndSourceIdentity','TestR16SceneImportRibbonPureMixedAndSpecializedSources','TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies','TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures','TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct','TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog','TestR3SceneImportModelSamplingIdentityCoversWrapAndEveryMip','TestR3SceneImportTextMDLFallbackKeepsActualFormat','TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene','TestR6SceneImportCliffRawSourcesKeepAllStaticLayers','TestSceneImportAcceptsValidatedOnePixelMipTail','TestSceneImportKeepsOriginalMipsAndIdentity','TestSceneImportMapFailureCannotBecomeClientFallback','TestSceneImportRejectsMalformedOnePixelMipTail');expectedMain=18}
  )
  $declaredRelatedMain=0;foreach($entry in $plans){$declaredRelatedMain+=$entry.expectedMain}
  if($plans.Count -ne 5 -or $declaredRelatedMain -ne 100){throw 'R16冻结相关集合不是五包100主'}
  $summary['selection']=[ordered]@{packageCount=$plans.Count;mainCount=$declaredRelatedMain;newMain=29;directOldMain=71;renderMain=27;appMain=20;sceneimportMain=18}
  $gpuName='TestR16RibbonActualVulkanStripMaterialsFlightsAndRecovery'
  $ctx.Environment.TERRAIN_V3_GPU_TEST='0'
  if($runMode -ceq 'gpu'){
    $plans=@([ordered]@{path='./internal/render';families=@();exact=@($gpuName);expectedMain=1})
    $fixtureDir=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R16_RIBBON_FIXTURE_DIR','Process')
    $oraclePath=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R16_RIBBON_ORACLE_PATH','Process')
    $oracleBytes=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R16_RIBBON_ORACLE_BYTES','Process')
    $oracleTicks=[Environment]::GetEnvironmentVariable('TERRAIN_V3_R16_RIBBON_ORACLE_MTIME_UTC_TICKS','Process')
    if(!$fixtureDir -or ![IO.Path]::IsPathFullyQualified($fixtureDir) -or !$oraclePath -or ![IO.Path]::IsPathFullyQualified($oraclePath) -or $oracleBytes -cnotmatch '^[0-9]{1,8}$' -or $oracleTicks -cnotmatch '^[0-9]{1,19}$'){throw 'R16 GPU缺根事前源审冻结的oracle绝对路径、大小与UTC ticks'}
    $fixtureDir=[IO.Path]::GetFullPath($fixtureDir);Assert-V3ChildPath $fixtureDir (Join-Path $project 'bin/0.17.0')
    $oraclePath=[IO.Path]::GetFullPath($oraclePath)
    if([IO.Path]::GetDirectoryName($oraclePath) -ine $fixtureDir){throw 'R16 oracle不是根冻结fixture目录的直接文件'}
    $oracleFiles=@([ordered]@{source=$oraclePath;root=$fixtureDir;bytes=[long]$oracleBytes;lastWriteTimeUtcTicks=[long]$oracleTicks})
    Assert-V3ChildPath $oraclePath $fixtureDir;Assert-V3FileSnapshot $oracleFiles[0]
    if($oracleFiles[0].bytes -le 0 -or $oracleFiles[0].bytes -gt 16777216){throw 'R16 oracle长度越界'}
    $oracle=Get-Content -LiteralPath $oraclePath -Raw -Encoding UTF8|ConvertFrom-Json
    if($oracle.Schema -ne 1 -or $oracle.FileIdentityMode -cne 'path-size-lastWriteTimeUtcTicks' -or $oracle.Version -cne '0.17.0' -or $oracle.Kind -cne 'r16-ribbon-gpu' -or $oracle.Width -ne 512 -or $oracle.Height -ne 384 -or @($oracle.Controls).Count -lt 100 -or @($oracle.Groups).Count -ne 12 -or @($oracle.Phases).Count -ne 5 -or $oracle.CopyCount -ne 5 -or $oracle.OldActualNoCaptureCount -ne 1 -or (@($oracle.Phases) -join '|') -cne 'G00|G01|G02|G03|G04' -or @($oracle.SourceFacts).Count -ne 5){throw 'R16独立oracle内容schema不符'}
    $oracleFiles+=[ordered]@{source=$oracle.InputPath;root=$fixtureDir;bytes=$oracle.InputBytes;lastWriteTimeUtcTicks=$oracle.InputLastWriteTimeUtcTicks}
    $oracleFiles+=[ordered]@{source=$oracle.GeneratorPath;root=(Join-Path $project 'tmp/r16-resume-20261026/b-gpu-input');bytes=$oracle.GeneratorBytes;lastWriteTimeUtcTicks=$oracle.GeneratorLastWriteTimeUtcTicks}
    foreach($fact in $oracle.SourceFacts){$oracleFiles+=[ordered]@{source=$fact.Path;root=(Join-Path $project 'tmp');bytes=$fact.Bytes;lastWriteTimeUtcTicks=$fact.LastWriteTimeUtcTicks}}
    $independentPaths=[Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
    # 嵌套元信息属于根事前源审的oracle全文；不能在此根据当前文件回填预期。
    foreach($f in $oracleFiles){Assert-V3ChildPath $f.source $f.root;if($f.bytes -le 0 -or $f.bytes -gt 16777216 -or !$independentPaths.Add($f.source)){throw 'R16 GPU事前独立输入/源事实路径重复或长度不符'};Assert-V3FileSnapshot $f}
    $input=Get-Content -LiteralPath $oracle.InputPath -Raw -Encoding UTF8|ConvertFrom-Json
    if($input.Schema -ne 1 -or $input.Version -cne '0.17.0' -or $input.Kind -cne 'r16-ribbon-gpu-input' -or @($input.Models).Count -lt 35){throw 'R16独立源输入shape不符'}
    foreach($model in $input.Models){$body=[Convert]::FromBase64String($model.MDXBase64);if($model.MDXBytes -le 0 -or $model.MDXBytes -gt 8388608 -or $body.Length -ne $model.MDXBytes -or $body.Length -lt 4 -or [Text.Encoding]::ASCII.GetString($body,0,4) -cne 'MDLX'){throw 'R16独立MDX长度或结构不符'}}
    $output=Join-Path $project ('bin/0.17.0/verification/'+$run);New-V3RunDirectory $output (Join-Path $project 'bin/0.17.0')
    $summary['independentGPUInputs']=$oracleFiles;$summary['gpuArtifacts']=$output
    $summary['gpuPlan']=[ordered]@{copyCount=5;actualOldNoCapture=1;independentControlGroups=12;indexABI='原WORD逐值零扩uint32/完整原槽/TriangleStrip'}
    $ctx.Environment.TERRAIN_V3_R16_RIBBON_FIXTURE_DIR=$fixtureDir;$ctx.Environment.TERRAIN_V3_R16_RIBBON_ORACLE_PATH=$oraclePath;$ctx.Environment.TERRAIN_V3_R16_RIBBON_ORACLE_BYTES=$oracleBytes;$ctx.Environment.TERRAIN_V3_R16_RIBBON_ORACLE_MTIME_UTC_TICKS=$oracleTicks;$ctx.Environment.TERRAIN_V3_R16_GPU_OUTPUT_DIRECTORY=$output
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
  $summary['stdout']=Get-V3FileSnapshot $stdout;$summary['stderr']=Get-V3FileSnapshot $stderr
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
  $preserved=(Test-V3GitStateEqual $beforeGit $afterGit) -and (Test-V3InventoryEqual $beforeFiles $afterFiles)
  foreach($toolFile in $toolFiles){Assert-V3FileSnapshot $toolFile}
  $summary.source['after']=$afterGit;$summary.source.preserved=$preserved
  if(!$preserved){throw '实际源码或依赖身份漂移，不能接受本次结果'}
  # 来源复核完成后切回实际合同阶段；编译失败不能被记成来源守卫失败。
  $phase='相关Go合同编译或执行结果'
  $failedCommands=@(for($i=0;$i -lt $runs.Count;$i++){if($runs[$i].exitCode -ne 0){[ordered]@{package=$commands[$i].package;selector=$commands[$i].selector;exitCode=$runs[$i].exitCode;stdoutPath=$runs[$i].stdoutPath;stderrPath=$runs[$i].stderrPath}}})
  $summary['failedCommands']=$failedCommands
  if($failedCommands.Count -or $main.fail -ne 0 -or $sub.fail -ne 0 -or $packages.fail -ne 0){throw '相关Go合同编译或执行失败，保留各包非零退出、原始日志与结束计数'}
  $phase='逐包逐主合同覆盖与零skip'
  if($coverageErrors.Count -or $main.pass -ne $expected.Count -or $packages.pass -ne $plans.Count -or $main.skip -ne 0 -or $sub.skip -ne 0 -or $packages.skip -ne 0){throw '逐包/逐主合同覆盖或零skip守卫不符'}
  if($runMode -ceq 'gpu'){foreach($f in $oracleFiles){Assert-V3ChildPath $f.source $f.root;Assert-V3FileSnapshot $f}}
  $summary.actualGPUExecuted=$runMode -ceq 'gpu' -and $gpuCandidate -and $preserved -and $failedCommands.Count -eq 0 -and $packages.pass -eq 1 -and $packages.fail -eq 0 -and $packages.skip -eq 0
  if($runMode -ceq 'gpu' -and !$summary.actualGPUExecuted){throw 'R16实际Vulkan门没有完整执行通过'}
  $summary.ready=$true;$summary.exitCode=0
}catch{$failure=$_;$summary.ready=$false;$summary.exitCode=1;$summary['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally{$summary['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'summary.json') ($summary|ConvertTo-Json -Depth 14)}
$summary|ConvertTo-Json -Depth 14
if($failure){throw $failure}
