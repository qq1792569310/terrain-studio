#Requires -Version 7.0
param(
  [ValidateSet('development','production')][string]$Mode='development',
  [string]$RunName='',
  [string]$RecordDirectory='',
  [string]$ExpectedSourceSHA='',
  [string]$GoPath='',
  [string]$CCPath='',
  [string]$CXXPath='',
  [string]$WindresPath='',
  [switch]$LibraryOnly
)

# 以下公共函数也供相关验证入口使用；LibraryOnly不发现工具、不创建目录、不启动进程。
function Write-V3NewText([string]$Path,[string]$Text) {
  $stream=[IO.File]::Open($Path,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::Read)
  try {$bytes=[Text.UTF8Encoding]::new($false).GetBytes($Text);$stream.Write($bytes,0,$bytes.Length);$stream.Flush($true)} finally {$stream.Dispose()}
}
function Copy-V3NewFile([string]$Source,[string]$Target) {
  $inputStream=[IO.File]::Open($Source,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
  try {$outputStream=[IO.File]::Open($Target,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::Read);try {$inputStream.CopyTo($outputStream);$outputStream.Flush($true)} finally {$outputStream.Dispose()}} finally {$inputStream.Dispose()}
}
function Get-V3SHA([string]$Path) { (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant() }
function Assert-V3ChildPath([string]$Path,[string]$Root) {
  $pathFull=[IO.Path]::GetFullPath($Path);$rootFull=[IO.Path]::GetFullPath($Root).TrimEnd('\','/')
  if(!$pathFull.StartsWith($rootFull+[IO.Path]::DirectorySeparatorChar,[StringComparison]::OrdinalIgnoreCase)){throw "路径不在批准目录内：$pathFull"}
  for($current=$pathFull;$current;$current=[IO.Path]::GetDirectoryName($current)) {
    if(Test-Path -LiteralPath $current){$item=Get-Item -LiteralPath $current -Force;if($item.Attributes -band [IO.FileAttributes]::ReparsePoint){throw "路径含重解析点：$current"}}
    if($current -ieq $rootFull){break}
  }
}
function New-V3RunDirectory([string]$Path,[string]$Root) {
  Assert-V3ChildPath $Path $Root
  if(Test-Path -LiteralPath $Path){throw "保留既有目录，拒绝覆盖：$Path"}
  [IO.Directory]::CreateDirectory($Path)|Out-Null
}
function Find-V3Tool([string]$Explicit,[string]$Name) {
  if($Explicit){$tool=Get-Command $Explicit -ErrorAction Stop}else{$tool=Get-Command $Name -CommandType Application -ErrorAction Stop|Select-Object -First 1}
  [IO.Path]::GetFullPath($tool.Source)
}
function Invoke-V3Process($Context,[string]$Executable,[string[]]$Arguments,[string]$LogName) {
  $info=[Diagnostics.ProcessStartInfo]::new();$info.FileName=$Executable;$info.WorkingDirectory=$Context.Project
  $info.UseShellExecute=$false;$info.CreateNoWindow=$true;$info.WindowStyle=[Diagnostics.ProcessWindowStyle]::Hidden
  $info.RedirectStandardOutput=$true;$info.RedirectStandardError=$true
  $info.StandardOutputEncoding=[Text.UTF8Encoding]::new($false);$info.StandardErrorEncoding=[Text.UTF8Encoding]::new($false)
  foreach($argument in $Arguments){$info.ArgumentList.Add($argument)}
  foreach($name in @($info.Environment.Keys)){if($name -like 'TERRAIN_*' -or $name -like 'TS_*'){$null=$info.Environment.Remove($name)}}
  foreach($name in $Context.Environment.Keys){$info.Environment[$name]=[string]$Context.Environment[$name]}
  $process=[Diagnostics.Process]::new();$process.StartInfo=$info;$started=[DateTime]::UtcNow
  try {
    if(!$process.Start()){throw "子进程不能启动：$Executable"}
    $stdout=$process.StandardOutput.ReadToEndAsync();$stderr=$process.StandardError.ReadToEndAsync();$process.WaitForExit()
    $out=$stdout.GetAwaiter().GetResult();$err=$stderr.GetAwaiter().GetResult();$code=$process.ExitCode
  } finally {$process.Dispose()}
  $outPath=Join-Path $Context.Record ($LogName+'.stdout.log');$errPath=Join-Path $Context.Record ($LogName+'.stderr.log')
  Write-V3NewText $outPath $out;Write-V3NewText $errPath $err
  [pscustomobject]@{exitCode=$code;stdout=$out;stderr=$err;stdoutPath=$outPath;stderrPath=$errPath;startedUtc=$started.ToString('o');finishedUtc=[DateTime]::UtcNow.ToString('o')}
}
function Invoke-V3Git($Context,[string]$Directory,[string[]]$Arguments,[string]$LogName) {
  $value=Invoke-V3Process $Context $Context.Git (@('--no-optional-locks','-c','core.quotepath=false','-C',$Directory)+$Arguments) $LogName
  if($value.exitCode -ne 0){throw "Git只读身份查询失败：$LogName"};$value.stdout.TrimEnd()
}
function Get-V3GitState($Context,[string]$Prefix) {
  $fw=Join-Path $Context.Project 'third_party/kaiju';$libs=Join-Path $fw 'src/libs'
  $rootSHA=Invoke-V3Git $Context $Context.Project @('rev-parse','--verify','HEAD') ($Prefix+'-head')
  $fwSHA=Invoke-V3Git $Context $fw @('rev-parse','--verify','HEAD') ($Prefix+'-framework-head')
  $libsSHA=Invoke-V3Git $Context $libs @('rev-parse','--verify','HEAD') ($Prefix+'-libs-head')
  $fwLink=Invoke-V3Git $Context $Context.Project @('ls-tree','HEAD','--','third_party/kaiju') ($Prefix+'-framework-link')
  $libsLink=Invoke-V3Git $Context $fw @('ls-tree','HEAD','--','src/libs') ($Prefix+'-libs-link')
  if($rootSHA -notmatch '^[0-9a-f]{40}$' -or $fwLink -notmatch ('^160000 commit '+$fwSHA+'\s') -or $libsLink -notmatch ('^160000 commit '+$libsSHA+'\s')){throw '实际依赖checkout与父仓gitlink不一致'}
  if($fwSHA -cne '7f68f14cca44633ca5b85c2193262bd2bedddab8' -or $libsSHA -cne '14ec049b64064ce7a2abd4679acbd2b5b00ba3ae'){throw '本阶段固定Kaiju/libs身份不匹配'}
  $rootStatus=Invoke-V3Git $Context $Context.Project @('status','--porcelain=v1','--untracked-files=all') ($Prefix+'-status')
  $fwStatus=Invoke-V3Git $Context $fw @('status','--porcelain=v1','--untracked-files=all') ($Prefix+'-framework-status')
  $libsStatus=Invoke-V3Git $Context $libs @('status','--porcelain=v1','--untracked-files=all') ($Prefix+'-libs-status')
  if($fwStatus -or $libsStatus){throw '固定第三方checkout有改动；不将可变依赖当作已固定输入'}
  [ordered]@{head=$rootSHA;status=$rootStatus;framework=$fwSHA;frameworkStatus=$fwStatus;libs=$libsSHA;libsStatus=$libsStatus;commitMatchesWorktree=![bool]$rootStatus}
}
function Get-V3Inventory([string]$Base,[string[]]$Names) {
  @(foreach($relative in @($Names|Sort-Object -Unique -CaseSensitive)) {
    $path=[IO.Path]::GetFullPath((Join-Path $Base $relative));$item=Get-Item -LiteralPath $path -Force
    if($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw "输入不是普通文件：$path"}
    [ordered]@{relativePath=$relative.Replace('\','/');source=$path;bytes=$item.Length;sha256=Get-V3SHA $path}
  })
}
function Get-V3ProductInventory([string]$Project) {
  $names=@()
  foreach($directory in @('cmd','internal','thirdparty','scripts','build')) {
    $path=Join-Path $Project $directory
    if(Test-Path -LiteralPath $path){foreach($item in Get-ChildItem -LiteralPath $path -Recurse -File -Force){$names+=[IO.Path]::GetRelativePath($Project,$item.FullName).Replace('\','/')}}
  }
  foreach($name in @('go.mod','go.sum','.gitattributes','.gitignore','.gitmodules')){if(Test-Path -LiteralPath (Join-Path $Project $name)){$names+=$name}}
  Get-V3Inventory $Project $names
}
function Get-V3Fingerprint($Entries) {
  $text=(@($Entries|ForEach-Object {$_.source+[char]0+$_.bytes+[char]0+$_.sha256}) -join "`n")
  $hasher=[Security.Cryptography.SHA256]::Create()
  try {([BitConverter]::ToString($hasher.ComputeHash([Text.UTF8Encoding]::new($false).GetBytes($text)))).Replace('-','').ToLowerInvariant()} finally {$hasher.Dispose()}
}
function New-V3Context([string]$Project,[string]$Record,[string]$GoExplicit,[string]$CCExplicit,[string]$CXXExplicit,[string]$WindresExplicit) {
  $scratch=Join-Path $Record 'process-temp';[IO.Directory]::CreateDirectory($scratch)|Out-Null
  $cache=Join-Path $Project 'tmp/tool-cache';Assert-V3ChildPath (Join-Path $cache 'go-build') (Join-Path $Project 'tmp')
  $ctx=[pscustomobject]@{Project=$Project;Record=$Record;Go=Find-V3Tool $GoExplicit 'go';Git=Find-V3Tool '' 'git';Compiler=$null;CXX='';Windres='';GoVersion='';GoEnvironment=$null;Environment=@{TMP=$scratch;TEMP=$scratch;GOTMPDIR=$scratch;GOCACHE=(Join-Path $cache 'go-build');GOPATH=(Join-Path $cache 'gopath');GOMODCACHE=(Join-Path $cache 'gopath/pkg/mod');GOENV='off';GOTOOLCHAIN='local';GOWORK='off';GOOS='windows';GOARCH='amd64';GOAMD64='v1';GOEXPERIMENT='';CGO_ENABLED='1';GOFLAGS='-mod=readonly'}}
  $candidates=if($CCExplicit){@(Find-V3Tool $CCExplicit 'gcc')}else{@(Get-Command gcc -All -CommandType Application -ErrorAction Stop|ForEach-Object {$_.Source}|Select-Object -Unique)}
  $valid=@();$i=0
  foreach($cc in $candidates){$machine=Invoke-V3Process $ctx $cc @('-dumpmachine') ('gcc-'+$i+'-machine');$version=Invoke-V3Process $ctx $cc @('-dumpfullversion','-dumpversion') ('gcc-'+$i+'-version');$i++;if($machine.exitCode -eq 0 -and $machine.stdout.Trim() -ceq 'x86_64-w64-mingw32' -and $version.exitCode -eq 0){$valid+=[pscustomobject]@{path=[IO.Path]::GetFullPath($cc);machine=$machine.stdout.Trim();version=[version]$version.stdout.Trim();sha256=Get-V3SHA $cc}}}
  if(!$valid.Count){throw 'PATH或显式参数中没有实际64位MinGW GCC'};$ctx.Compiler=$valid|Sort-Object version -Descending|Select-Object -First 1
  $compilerDir=Split-Path -Parent $ctx.Compiler.path;$leaf=Split-Path -Leaf $ctx.Compiler.path
  if($CXXExplicit){$ctx.CXX=Find-V3Tool $CXXExplicit 'g++'}else{$ctx.CXX=Join-Path $compilerDir ($leaf -replace 'gcc(?:\.exe)?$','g++.exe')}
  if($WindresExplicit){$ctx.Windres=Find-V3Tool $WindresExplicit 'windres'}else{$ctx.Windres=Join-Path $compilerDir ($leaf -replace 'gcc(?:\.exe)?$','windres.exe')}
  foreach($tool in @($ctx.CXX,$ctx.Windres)){if(!(Test-Path -LiteralPath $tool -PathType Leaf)){throw "选定64位工具链缺少组件：$tool"}}
  $cxxMachine=Invoke-V3Process $ctx $ctx.CXX @('-dumpmachine') 'cxx-machine';if($cxxMachine.exitCode -ne 0 -or $cxxMachine.stdout.Trim() -cne 'x86_64-w64-mingw32'){throw 'C++编译器不是64位MinGW'}
  $ctx.Environment.CC=$ctx.Compiler.path;$ctx.Environment.CXX=$ctx.CXX;$ctx.Environment.PATH=$compilerDir+';'+[Environment]::GetEnvironmentVariable('PATH','Process');$ctx.Environment.CGO_LDFLAGS='-static -static-libgcc -static-libstdc++'
  $goVersion=Invoke-V3Process $ctx $ctx.Go @('version') 'go-version';if($goVersion.exitCode -ne 0 -or $goVersion.stdout.Trim() -notmatch '^go version go1\.26\.\d+ windows/amd64$'){throw '本阶段需要实际Windows/amd64 Go1.26.x；脚本不安装或切换SDK'};$ctx.GoVersion=$goVersion.stdout.Trim()
  $envResult=Invoke-V3Process $ctx $ctx.Go @('env','-json','GOOS','GOARCH','GOAMD64','GOEXPERIMENT','CGO_ENABLED','GOVERSION','GOMOD','GOCACHE','GOMODCACHE','GOTMPDIR','GOTOOLCHAIN') 'go-environment'
  if($envResult.exitCode -ne 0){throw 'Go子进程环境查询失败'};$ctx.GoEnvironment=$envResult.stdout|ConvertFrom-Json
  if($ctx.GoEnvironment.GOOS -cne 'windows' -or $ctx.GoEnvironment.GOARCH -cne 'amd64' -or $ctx.GoEnvironment.CGO_ENABLED -cne '1' -or [IO.Path]::GetFullPath($ctx.GoEnvironment.GOMOD) -ine (Join-Path $Project 'go.mod')){throw 'Go实际目标或模块不是当前独立V3'}
  $ctx
}
function Convert-V3GoStream([string]$Text) {
  $reader=[Newtonsoft.Json.JsonTextReader]::new([IO.StringReader]::new($Text));$reader.SupportMultipleContent=$true
  try {while($reader.Read()){$item=[Newtonsoft.Json.Linq.JObject]::Load($reader);$item.ToString([Newtonsoft.Json.Formatting]::None)|ConvertFrom-Json}} finally {$reader.Close()}
}
function Get-V3SelectedInputs($Context,[string]$Package,[string]$Prefix) {
  $selection=Invoke-V3Process $Context $Context.Go @('list','-deps','-json',$Package) $Prefix
  if($selection.exitCode -ne 0){throw "实际构建选源失败：$Prefix"}
  $records=@();$seen=[Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
  foreach($packageInfo in Convert-V3GoStream $selection.stdout){
    if(!$packageInfo.PSObject.Properties['Dir']){continue}
    foreach($field in @('GoFiles','CgoFiles','CFiles','CXXFiles','MFiles','HFiles','FFiles','SFiles','SwigFiles','SwigCXXFiles','SysoFiles','EmbedFiles')){
      if(!$packageInfo.PSObject.Properties[$field]){continue}
      foreach($name in $packageInfo.$field){$path=[IO.Path]::GetFullPath((Join-Path $packageInfo.Dir $name));if($seen.Add($path)){$file=Get-Item -LiteralPath $path -Force;if($file.PSIsContainer -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw "选源不是普通文件：$path"};$records+=[ordered]@{source=$path;bytes=$file.Length;sha256=Get-V3SHA $path}}}
    }
  }
  @($records|Sort-Object {$_.source} -CaseSensitive)
}
function Get-V3EmbedPackage($Context,[string]$Package,[string]$Prefix) {
  $selected=Invoke-V3Process $Context $Context.Go @('list','-json',$Package) $Prefix
  if($selected.exitCode -ne 0){throw "嵌入资源选源失败：$Package"};$p=$selected.stdout|ConvertFrom-Json
  $embedded=if($p.PSObject.Properties['EmbedFiles']){@($p.EmbedFiles)}else{@()}
  $names=@(@($p.GoFiles)+$embedded)
  if($Package -ceq 'terrainstudiokaijuv3/thirdparty'){$names+='VULKAN-LOADER.md'}
  [ordered]@{directory=$p.Dir;embedPatterns=@($p.EmbedPatterns);embeddedFiles=$embedded;inputs=@(Get-V3Inventory $p.Dir $names)}
}
function Get-V3PE([string]$Path) {
  $stream=[IO.File]::OpenRead($Path);$reader=[IO.BinaryReader]::new($stream)
  try {if($reader.ReadUInt16() -ne 0x5a4d){throw '成品没有MZ头'};$stream.Position=0x3c;$peOffset=$reader.ReadUInt32();$stream.Position=$peOffset;if($reader.ReadUInt32() -ne 0x4550){throw '成品没有PE头'};$machine=$reader.ReadUInt16();$stream.Position=$peOffset+24;$optional=$reader.ReadUInt16();$stream.Position=$peOffset+24+68;$subsystem=$reader.ReadUInt16()} finally {$reader.Dispose();$stream.Dispose()}
  if($machine -ne 0x8664 -or $optional -ne 0x20b){throw '成品不是AMD64 PE32+'}
  $v=[Diagnostics.FileVersionInfo]::GetVersionInfo($Path)
  [ordered]@{machine='AMD64';machineValue=$machine;pe32Plus=$true;subsystem=$subsystem;fileVersion=$v.FileVersion;productVersion=$v.ProductVersion;fixedFileVersion=(@($v.FileMajorPart,$v.FileMinorPart,$v.FileBuildPart,$v.FilePrivatePart)-join '.');fixedProductVersion=(@($v.ProductMajorPart,$v.ProductMinorPart,$v.ProductBuildPart,$v.ProductPrivatePart)-join '.')}
}

if($LibraryOnly){return}
$ErrorActionPreference='Stop';Set-StrictMode -Version Latest
$project=Split-Path -Parent $PSScriptRoot
if((Get-Content -LiteralPath (Join-Path $project 'go.mod') -Raw) -notmatch '(?m)^module terrainstudiokaijuv3\s*$'){throw '构建入口不在独立V3模块'}
if(!$RunName){$RunName='build-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'-'+[guid]::NewGuid().ToString('N').Substring(0,8)}
if($RunName -notmatch '^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$'){throw 'RunName仅允许有界ASCII字母、数字、点、下划线和连字符'}
if(!$RecordDirectory){$RecordDirectory=Join-Path $project ('tmp/build/'+$RunName)}
$record=[IO.Path]::GetFullPath($RecordDirectory,$project);New-V3RunDirectory $record (Join-Path $project 'tmp')
$result=[ordered]@{ready=$false;version='0.13.0';mode=$Mode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;artifact=$null;limitations=@('只编译与核CLI/PE，不启动GUI、不封存版本、不打标签或推送','实际渲染、编辑、保存重开须由根另行集中验收','主包路径因bin冻结目录变化；Go源码原字节与真实选源均记录','源码工作区若有维护改动如实记录，不能只用HEAD冒充整工作区字节')}
$failure=$null;$phase='工具与来源'
try {
  $ctx=New-V3Context $project $record $GoPath $CCPath $CXXPath $WindresPath
  $beforeGit=Get-V3GitState $ctx 'before';$sourceSHA=$beforeGit.head
  if($ExpectedSourceSHA -and $ExpectedSourceSHA -cne $sourceSHA){throw '当前HEAD不是指定冻结来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $result['source']=[ordered]@{sha=$sourceSHA;before=$beforeGit;fingerprint=Get-V3Fingerprint $beforeFiles;preserved=$false}
  $result['tools']=[ordered]@{go=$ctx.Go;goSHA256=Get-V3SHA $ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX;cxxSHA256=Get-V3SHA $ctx.CXX;windres=$ctx.Windres;windresSHA256=Get-V3SHA $ctx.Windres};$result['childEnvironment']=$ctx.GoEnvironment
  $output=Join-Path $project ('bin/0.13.0/'+$sourceSHA+'/'+$RunName);New-V3RunDirectory $output (Join-Path $project 'bin')
  $mainDirectory=Join-Path $output 'main-package';[IO.Directory]::CreateDirectory($mainDirectory)|Out-Null
  $sourceMain=Join-Path $project 'cmd/terrain-studio';$sourceNames=@(Get-ChildItem -LiteralPath $sourceMain -File|Where-Object {$_.Name -like '*.go' -and $_.Name -notlike '*_test.go'}|Sort-Object Name)
  if(!$sourceNames.Count -or @($sourceNames|Where-Object {$_.Name -ceq 'main.go'}).Count -ne 1){throw '缺少真实main.go'}
  $unexpected=@(Get-ChildItem -LiteralPath $sourceMain -File|Where-Object {$_.Name -notlike '*.go'});if($unexpected.Count){throw '主包有未支持的非Go输入，须先明确冻结范围'}
  $mainSources=@(foreach($file in $sourceNames){$text=Get-Content -LiteralPath $file.FullName -Raw;if($text -notmatch '(?m)^package main\s*$' -or $text -match '//go:(embed|linkname|cgo_)' -or $text -match '(?m)^\s*(?:import\s+)?"C"\s*$' -or $text -match '"(?:\./|\.\./)'){throw ('主包出现未支持的embed/cgo/相对输入：'+$file.Name)};$frozen=Join-Path $mainDirectory $file.Name;Copy-V3NewFile $file.FullName $frozen;[ordered]@{source=$file.FullName;frozen=$frozen;bytes=$file.Length;sha256=Get-V3SHA $frozen}})
  $versionSource=Get-Content -LiteralPath (Join-Path $project 'internal/app/types.go') -Raw
  if($versionSource -notmatch 'const Version = "0\.13\.0"'){throw '应用版本不是本阶段0.13.0'}
  $resource=Join-Path $project 'build/windows/version.rc';$resourceText=Get-Content -LiteralPath $resource -Raw
  if($resourceText -notmatch 'FILEVERSION\s+0,13,0,0' -or $resourceText -notmatch 'PRODUCTVERSION\s+0,13,0,0' -or !$resourceText.Contains('"FileVersion", "0.13.0\0"') -or !$resourceText.Contains('"ProductVersion", "0.13.0\0"')){throw 'PE资源版本与应用版本不一致'}
  $resourceCopy=Join-Path $output 'version.rc';Copy-V3NewFile $resource $resourceCopy;$resourceSHA=Get-V3SHA $resource
  $syso=Join-Path $mainDirectory 'version_windows_amd64.syso';$phase='Windows版本资源'
  $resourceCheck=Invoke-V3Process $ctx $ctx.Windres @('--codepage=65001','-F','pe-x86-64','-i',$resourceCopy,'-O','coff','-o',$syso) 'windres'
  if($resourceCheck.exitCode -ne 0){throw "Windows资源编译退出$($resourceCheck.exitCode)"}
  $coff=[IO.File]::ReadAllBytes($syso);if($coff.Length -lt 20 -or [BitConverter]::ToUInt16($coff,0) -ne 0x8664){throw '资源对象不是AMD64 COFF'}
  $package='./'+[IO.Path]::GetRelativePath($project,$mainDirectory).Replace('\','/');$mainCheck=Invoke-V3Process $ctx $ctx.Go @('list','-json',$package) 'go-main-selection'
  if($mainCheck.exitCode -ne 0){throw '冻结主包选源查询失败'};$selectedMain=$mainCheck.stdout|ConvertFrom-Json
  if([IO.Path]::GetFullPath($selectedMain.Dir) -ine $mainDirectory -or $selectedMain.Name -cne 'main' -or @($selectedMain.GoFiles).Count -lt 1 -or !$selectedMain.PSObject.Properties['SysoFiles'] -or @($selectedMain.SysoFiles).Count -ne 1 -or $selectedMain.SysoFiles[0] -cne 'version_windows_amd64.syso' -or ($selectedMain.PSObject.Properties['CgoFiles'] -and @($selectedMain.CgoFiles).Count) -or ($selectedMain.PSObject.Properties['EmbedFiles'] -and @($selectedMain.EmbedFiles).Count)){throw '实际冻结主包输入与合同不符'}
  $runtimeBefore=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/thirdparty' 'go-runtime-before';$hostBefore=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/internal/nativehost' 'go-host-assets-before'
  $renderBefore=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/internal/render' 'go-render-shaders-before'
  foreach($required in @('assets/terrain.vert.spv','assets/blight.frag.spv')){if($renderBefore.embeddedFiles -cnotcontains $required){throw "既有render内嵌缺少受控输入：$required"}}
  foreach($required in @('vulkan-1.dll','licenses/Vulkan-Loader-LICENSE.txt','licenses/Vulkan-Loader-THIRD-PARTY-NOTICES.txt','licenses/Kaiju-Stock-LICENSE.txt')){if($runtimeBefore.embeddedFiles -cnotcontains $required){throw "实际runtime缺少固定输入：$required"}}
  $metadata=Get-Content -LiteralPath (Join-Path $project 'thirdparty/vulkan_loader.go') -Raw
  $loaderVersion=[regex]::Match($metadata,'VulkanLoaderVersion\s+string\s*=\s*"([0-9.]+)"').Groups[1].Value;$loaderSHA=[regex]::Match($metadata,'VulkanLoaderSHA256\s+string\s*=\s*"([0-9a-f]{64})"').Groups[1].Value;$loaderBytes=[regex]::Match($metadata,'(?m)^\s*VulkanLoaderBytes\s*=\s*([0-9]+)\s*$').Groups[1].Value
  $loader=@($runtimeBefore.inputs|Where-Object {$_.relativePath -ceq 'vulkan-1.dll'});if(!$loaderVersion -or !$loaderSHA -or !$loaderBytes -or $loader.Count -ne 1 -or $loader[0].sha256 -cne $loaderSHA -or $loader[0].bytes -ne [long]$loaderBytes){throw '固定loader元数据与实际内嵌字节不符'}
  $loaderPE=Get-V3PE $loader[0].source;if($loaderPE.fixedFileVersion -cne $loaderVersion){throw 'loader实际PE版本与固定元数据不符'}
  $result['vulkanLoader']=[ordered]@{relativePath='vulkan-1.dll';version=$loaderVersion;bytes=$loader[0].bytes;sha256=$loaderSHA}
  $selectedBefore=@(Get-V3SelectedInputs $ctx $package 'go-dependencies-before');Write-V3NewText (Join-Path $record 'selected-inputs-before.json') ($selectedBefore|ConvertTo-Json -Depth 5)
  $phase='唯一Go编译';$candidate=Join-Path $output 'terrain-studio.compiled.exe';$target=Join-Path $output 'terrain-studio-kaiju-v3-0.13.0.exe'
  $ldflags='-linkmode=external';if($Mode -eq 'production'){$ldflags+=' -s -w -H=windowsgui'}
  $arguments=@('build','-trimpath','-buildvcs=false','-ldflags',$ldflags,'-o',$candidate,$package);$build=Invoke-V3Process $ctx $ctx.Go $arguments 'go-build';$result['command']=[ordered]@{executable=$ctx.Go;arguments=$arguments};$result['exitCode']=$build.exitCode
  if($build.exitCode -ne 0){throw "Go构建退出$($build.exitCode)；原日志保持"}
  $phase='CLI与PE身份';$pe=Get-V3PE $candidate
  if($pe.fixedFileVersion -cne '0.13.0.0' -or $pe.fixedProductVersion -cne '0.13.0.0' -or $pe.fileVersion -cne '0.13.0' -or $pe.productVersion -cne '0.13.0'){throw '实际成品PE版本不是0.13.0'}
  $runtimePath=Join-Path $output 'terrain-studio-kaiju-v3-runtime';if(Test-Path -LiteralPath $runtimePath){throw 'CLI版本核验前出现未预期runtime提取'}
  $cli=Invoke-V3Process $ctx $candidate @('--version') 'cli-version';if($cli.exitCode -ne 0 -or $cli.stdout.Trim() -cne 'terrain-studio-kaiju-v3 0.13.0' -or (Test-Path -LiteralPath $runtimePath)){throw '实际CLI版本或无初始化约定不符'}
  $buildInfo=Invoke-V3Process $ctx $ctx.Go @('version','-m',$candidate) 'go-buildinfo';if($buildInfo.exitCode -ne 0){throw '成品Go buildinfo读取失败'}
  $phase='前后输入守卫';$afterGit=Get-V3GitState $ctx 'after';$afterFiles=@(Get-V3ProductInventory $project);$selectedAfter=@(Get-V3SelectedInputs $ctx $package 'go-dependencies-after')
  $runtimeAfter=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/thirdparty' 'go-runtime-after';$hostAfter=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/internal/nativehost' 'go-host-assets-after'
  $renderAfter=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/internal/render' 'go-render-shaders-after'
  Write-V3NewText (Join-Path $record 'product-inputs-after.json') ($afterFiles|ConvertTo-Json -Depth 5);Write-V3NewText (Join-Path $record 'selected-inputs-after.json') ($selectedAfter|ConvertTo-Json -Depth 5)
  $preserved=($beforeGit|ConvertTo-Json -Compress) -ceq ($afterGit|ConvertTo-Json -Compress) -and (Get-V3Fingerprint $beforeFiles) -ceq (Get-V3Fingerprint $afterFiles) -and (Get-V3Fingerprint $selectedBefore) -ceq (Get-V3Fingerprint $selectedAfter)
  $runtimePreserved=(Get-V3Fingerprint $runtimeBefore.inputs) -ceq (Get-V3Fingerprint $runtimeAfter.inputs) -and (@($runtimeBefore.embeddedFiles)-join "`n") -ceq (@($runtimeAfter.embeddedFiles)-join "`n")
  $hostPreserved=(Get-V3Fingerprint $hostBefore.inputs) -ceq (Get-V3Fingerprint $hostAfter.inputs) -and (@($hostBefore.embeddedFiles)-join "`n") -ceq (@($hostAfter.embeddedFiles)-join "`n")
  $renderPreserved=(Get-V3Fingerprint $renderBefore.inputs) -ceq (Get-V3Fingerprint $renderAfter.inputs) -and (@($renderBefore.embeddedFiles)-join "`n") -ceq (@($renderAfter.embeddedFiles)-join "`n")
  foreach($entry in $mainSources){if($entry.sha256 -cne (Get-V3SHA $entry.source) -or $entry.sha256 -cne (Get-V3SHA $entry.frozen)){$preserved=$false}}
  if($result.tools.goSHA256 -cne (Get-V3SHA $ctx.Go) -or $result.tools.compiler.sha256 -cne (Get-V3SHA $ctx.Compiler.path) -or $result.tools.cxxSHA256 -cne (Get-V3SHA $ctx.CXX) -or $result.tools.windresSHA256 -cne (Get-V3SHA $ctx.Windres)){$preserved=$false}
  if($resourceSHA -cne (Get-V3SHA $resource) -or $resourceSHA -cne (Get-V3SHA $resourceCopy)){$preserved=$false}
  $result.source['after']=$afterGit;$result.source.preserved=$preserved;$runtimeBefore['sourcePreserved']=$runtimePreserved;$hostBefore['sourcePreserved']=$hostPreserved;$result['runtimePackage']=$runtimeBefore;$result['hostAssets']=$hostBefore
  $result['mainPackage']=[ordered]@{path=$package;importPath=$selectedMain.ImportPath;sources=$mainSources;goFiles=@($selectedMain.GoFiles);sysoFiles=@($selectedMain.SysoFiles);sourcePreserved=$preserved};$result['resource']=[ordered]@{source=$resource;frozen=$resourceCopy;sha256=$resourceSHA;syso=$syso;sysoSHA256=Get-V3SHA $syso};$result['buildInfo']=$buildInfo.stdout;$result['cliVersion']=$cli.stdout.Trim()
  $renderBefore['sourcePreserved']=$renderPreserved;$result['renderAssets']=$renderBefore
  if(!$preserved -or !$runtimePreserved -or !$hostPreserved -or !$renderPreserved){throw '源码、gitlink、实际选源或内嵌资源漂移；只保留候选，不发布目标'}
  $phase='CreateNew发布';Copy-V3NewFile $candidate $target;if((Get-V3SHA $candidate) -cne (Get-V3SHA $target)){throw '发布副本与唯一编译候选SHA不符'}
  $result['artifact']=[ordered]@{path=$target;bytes=(Get-Item -LiteralPath $target).Length;sha256=Get-V3SHA $target;pe=$pe;fileVersion=$pe.fileVersion;productVersion=$pe.productVersion};$result.ready=$true;$result.exitCode=0
} catch {$failure=$_;$result.ready=$false;if($result.exitCode -eq 0){$result.exitCode=1};$result['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally {$result['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'build-result.json') ($result|ConvertTo-Json -Depth 12)}
$result|ConvertTo-Json -Depth 12
if($failure){throw $failure}
