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
  $before=Get-V3FileSnapshot $Source
  $inputStream=[IO.File]::Open($Source,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
  try {$outputStream=[IO.File]::Open($Target,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::Read);try {$inputStream.CopyTo($outputStream);$outputStream.Flush($true)} finally {$outputStream.Dispose()}} finally {$inputStream.Dispose()}
  Assert-V3FileSnapshot $before
  if(!(Test-V3FileBytesEqual $Source $Target)){throw "CreateNew副本与原字节不符：$Target"}
}
# 仅供未迁移的历史 LibraryOnly 调用者兼容；本轮 build/verify 执行链不调用这两个旧摘要 API。
function Get-V3SHA([string]$Path) { (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant() }
function Get-V3FileSnapshot([string]$Path) {
  $full=[IO.Path]::GetFullPath($Path);$item=Get-Item -LiteralPath $full -Force
  if($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw "输入不是普通文件：$full"}
  [ordered]@{source=$full;bytes=[long]$item.Length;lastWriteTimeUtcTicks=[long]$item.LastWriteTimeUtc.Ticks}
}
function Test-V3InventoryEqual($Before,$After) {
  $left=@($Before|Sort-Object source -CaseSensitive);$right=@($After|Sort-Object source -CaseSensitive)
  if($left.Count -ne $right.Count){return $false}
  for($i=0;$i -lt $left.Count;$i++){
    if($left[$i].source -cne $right[$i].source -or $left[$i].bytes -ne $right[$i].bytes -or $left[$i].lastWriteTimeUtcTicks -ne $right[$i].lastWriteTimeUtcTicks){return $false}
  }
  $true
}
function Assert-V3FileSnapshot($Expected) {
  if(![IO.Path]::IsPathFullyQualified($Expected.source) -or $Expected.bytes -lt 0 -or $Expected.lastWriteTimeUtcTicks -le 0){throw '冻结文件元信息不完整'}
  $actual=Get-V3FileSnapshot $Expected.source
  if(!(Test-V3InventoryEqual @($Expected) @($actual))){throw "冻结路径、大小或UTC ticks漂移：$($Expected.source)"}
}
function Test-V3FileBytesEqual([string]$Left,[string]$Right) {
  $a=[IO.File]::Open($Left,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
  try {
    $b=[IO.File]::Open($Right,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
    try {
      if($a.Length -ne $b.Length){return $false}
      $ab=[byte[]]::new(65536);$bb=[byte[]]::new(65536)
      while($a.Position -lt $a.Length){
        $length=[int][Math]::Min($ab.Length,$a.Length-$a.Position);$an=0;$bn=0
        while($an -lt $length){$read=$a.Read($ab,$an,$length-$an);if(!$read){return $false};$an+=$read}
        while($bn -lt $length){$read=$b.Read($bb,$bn,$length-$bn);if(!$read){return $false};$bn+=$read}
        # 等长分块的可逆字节编码逐值相等；不计算文件摘要。
        if([Convert]::ToBase64String($ab,0,$length) -cne [Convert]::ToBase64String($bb,0,$length)){return $false}
      }
      $b.Position -eq $b.Length
    } finally {$b.Dispose()}
  } finally {$a.Dispose()}
}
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
  if($fwSHA -cne '7bcb1025499f5105236c57f58f7b4aa549ec8bbb' -or $libsSHA -cne '14ec049b64064ce7a2abd4679acbd2b5b00ba3ae'){throw '本阶段固定Kaiju/libs身份不匹配'}
  $rootStatus=Invoke-V3Git $Context $Context.Project @('status','--porcelain=v1','--untracked-files=all') ($Prefix+'-status')
  # dirty状态字符串相同也可能有源码漂移；保存HEAD到当前产品路径的实际diff，不读取用户config。
  $productDiff=Invoke-V3Process $Context $Context.Git @('--no-optional-locks','-c','core.quotepath=false','-C',$Context.Project,'diff','--no-ext-diff','--no-textconv','--binary','HEAD','--','cmd','internal','thirdparty','scripts','build','go.mod','go.sum','.gitattributes','.gitignore','.gitmodules') ($Prefix+'-product-diff')
  if($productDiff.exitCode -ne 0){throw 'Git产品diff只读查询失败'}
  $fwStatus=Invoke-V3Git $Context $fw @('status','--porcelain=v1','--untracked-files=all') ($Prefix+'-framework-status')
  $libsStatus=Invoke-V3Git $Context $libs @('status','--porcelain=v1','--untracked-files=all') ($Prefix+'-libs-status')
  if($fwStatus -or $libsStatus){throw '固定第三方checkout有改动；不将可变依赖当作已固定输入'}
  [ordered]@{head=$rootSHA;status=$rootStatus;productDiffFile=(Get-V3FileSnapshot $productDiff.stdoutPath);framework=$fwSHA;frameworkStatus=$fwStatus;libs=$libsSHA;libsStatus=$libsStatus;commitMatchesWorktree=![bool]$rootStatus}
}
function Test-V3GitStateEqual($Before,$After) {
  foreach($field in @('head','status','framework','frameworkStatus','libs','libsStatus','commitMatchesWorktree')){if($Before.$field -cne $After.$field){return $false}}
  Assert-V3FileSnapshot $Before.productDiffFile;Assert-V3FileSnapshot $After.productDiffFile
  Test-V3FileBytesEqual $Before.productDiffFile.source $After.productDiffFile.source
}
function Get-V3Inventory([string]$Base,[string[]]$Names) {
  @(foreach($relative in @($Names|Sort-Object -Unique -CaseSensitive)) {
    $path=[IO.Path]::GetFullPath((Join-Path $Base $relative));$item=Get-Item -LiteralPath $path -Force
    if($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)){throw "输入不是普通文件：$path"}
    [ordered]@{relativePath=$relative.Replace('\','/');source=$path;bytes=[long]$item.Length;lastWriteTimeUtcTicks=[long]$item.LastWriteTimeUtc.Ticks}
  })
}
function Get-V3ProductInventory([string]$Project) {
  $names=@()
  foreach($directory in @('cmd','internal','thirdparty','scripts','build')) {
    $path=Join-Path $Project $directory
    # 先枚举路径名并排除用户配置，再由Get-V3Inventory读取实际产品输入元信息。
    if(Test-Path -LiteralPath $path){foreach($filePath in [IO.Directory]::EnumerateFiles($path,'*',[IO.SearchOption]::AllDirectories)){if([IO.Path]::GetFileName($filePath) -ine 'config.json'){$names+=[IO.Path]::GetRelativePath($Project,$filePath).Replace('\','/')}}}
  }
  foreach($name in @('go.mod','go.sum','.gitattributes','.gitignore','.gitmodules')){if(Test-Path -LiteralPath (Join-Path $Project $name)){$names+=$name}}
  Get-V3Inventory $Project $names
}
function Get-V3Fingerprint($Entries) {
  # 仅为历史 API 保留；新调用者使用 Test-V3InventoryEqual，不能将元信息写成伪摘要。
  $text=(@($Entries|ForEach-Object {$_.source+[char]0+$_.bytes+[char]0+$_.sha256}) -join "`n")
  $hasher=[Security.Cryptography.SHA256]::Create()
  try {([BitConverter]::ToString($hasher.ComputeHash([Text.UTF8Encoding]::new($false).GetBytes($text)))).Replace('-','').ToLowerInvariant()} finally {$hasher.Dispose()}
}
function New-V3Context([string]$Project,[string]$Record,[string]$GoExplicit,[string]$CCExplicit,[string]$CXXExplicit,[string]$WindresExplicit,[string]$GoWorkDirectory='') {
  $scratch=Join-Path $Record 'process-temp';[IO.Directory]::CreateDirectory($scratch)|Out-Null
  # 空参保持历史 LibraryOnly 调用；显式 Go work 只接纳全新 bin 内目录。
  $goWork=$scratch
  if($GoWorkDirectory){
    if(![IO.Path]::IsPathFullyQualified($GoWorkDirectory)){throw 'Go work必须是项目bin内绝对路径'}
    $goWork=[IO.Path]::GetFullPath($GoWorkDirectory)
    New-V3RunDirectory $goWork (Join-Path $Project 'bin')
  }
  $cache=Join-Path $Project 'tmp/tool-cache';Assert-V3ChildPath (Join-Path $cache 'go-build') (Join-Path $Project 'tmp')
  $ctx=[pscustomobject]@{Project=$Project;Record=$Record;Go=Find-V3Tool $GoExplicit 'go';Git=Find-V3Tool '' 'git';Compiler=$null;CXX='';Windres='';GoVersion='';GoEnvironment=$null;Environment=@{TMP=$scratch;TEMP=$scratch;GOTMPDIR=$goWork;GOCACHE=(Join-Path $cache 'go-build');GOPATH=(Join-Path $cache 'gopath');GOMODCACHE=(Join-Path $cache 'gopath/pkg/mod');GOENV='off';GOTOOLCHAIN='local';GOWORK='off';GOOS='windows';GOARCH='amd64';GOAMD64='v1';GOEXPERIMENT='';CGO_ENABLED='1';GOFLAGS='-mod=readonly'}}
  $candidates=if($CCExplicit){@(Find-V3Tool $CCExplicit 'gcc')}else{@(Get-Command gcc -All -CommandType Application -ErrorAction Stop|ForEach-Object {$_.Source}|Select-Object -Unique)}
  $valid=@();$i=0
  foreach($cc in $candidates){$file=Get-V3FileSnapshot $cc;$machine=Invoke-V3Process $ctx $cc @('-dumpmachine') ('gcc-'+$i+'-machine');$version=Invoke-V3Process $ctx $cc @('-dumpfullversion','-dumpversion') ('gcc-'+$i+'-version');$i++;Assert-V3FileSnapshot $file;if($machine.exitCode -eq 0 -and $machine.stdout.Trim() -ceq 'x86_64-w64-mingw32' -and $version.exitCode -eq 0){$valid+=[pscustomobject]@{path=[IO.Path]::GetFullPath($cc);machine=$machine.stdout.Trim();version=[version]$version.stdout.Trim();file=$file}}}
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
  if($GoWorkDirectory -and [IO.Path]::GetFullPath([string]$ctx.GoEnvironment.GOTMPDIR) -ine $goWork){throw 'Go实际GOTMPDIR与请求的工作目录不同'}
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
      foreach($name in $packageInfo.$field){$path=[IO.Path]::GetFullPath((Join-Path $packageInfo.Dir $name));if($seen.Add($path)){$records+=Get-V3FileSnapshot $path}}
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
$result=[ordered]@{ready=$false;version=$null;mode=$Mode;recordDirectory=$record;startedUtc=[DateTime]::UtcNow.ToString('o');exitCode=1;artifact=$null;limitations=@('只编译与核CLI/PE，不启动GUI、不封存版本、不打标签或推送','实际渲染、编辑、保存重开须由根另行集中验收','主包路径因bin冻结目录变化；Go源码原字节与真实选源均记录','源码工作区若有维护改动如实记录，不能只用HEAD冒充整工作区字节')}
$failure=$null;$phase='工具与来源'
try {
  $versionSource=Get-Content -LiteralPath (Join-Path $project 'internal/app/types.go') -Raw
  $version=[regex]::Match($versionSource,'(?m)^const[ \t]+Version[ \t]*=[ \t]*"([0-9]+\.[0-9]+\.[0-9]+)"[ \t]*\r?$').Groups[1].Value
  if(!$version){throw '应用版本须为三段数字'}
  $result.version=$version
  $versionRoot=Join-Path $project ('bin/'+$version)
  # 正式构建独占 Go 内部对象目录；日志、缓存和普通进程临时文件仍留 tmp。
  $goWorkRoot=Join-Path $versionRoot ('verification/'+$RunName)
  $goWorkDirectory=Join-Path $goWorkRoot 'go-work'
  $result['goWork']=[ordered]@{directory=$goWorkRoot;requested=$goWorkDirectory;actual=$null;matchesRequested=$false}
  New-V3RunDirectory $goWorkRoot (Join-Path $project 'bin')
  $ctx=New-V3Context $project $record $GoPath $CCPath $CXXPath $WindresPath $goWorkDirectory
  $result.goWork['actual']=[string]$ctx.GoEnvironment.GOTMPDIR
  $result.goWork['matchesRequested']=([IO.Path]::GetFullPath([string]$ctx.GoEnvironment.GOTMPDIR) -ieq $goWorkDirectory)
  $beforeGit=Get-V3GitState $ctx 'before';$sourceSHA=$beforeGit.head
  if($ExpectedSourceSHA -and $ExpectedSourceSHA -cne $sourceSHA){throw '当前HEAD不是指定冻结来源'}
  $beforeFiles=@(Get-V3ProductInventory $project);Write-V3NewText (Join-Path $record 'product-inputs-before.json') ($beforeFiles|ConvertTo-Json -Depth 5)
  $result['source']=[ordered]@{sha=$sourceSHA;before=$beforeGit;inventoryMode='path-size-lastWriteTimeUtcTicks';preserved=$false}
  $toolFiles=@(foreach($tool in @($ctx.Go,$ctx.Git,$ctx.Compiler.path,$ctx.CXX,$ctx.Windres)|Sort-Object -Unique){Get-V3FileSnapshot $tool})
  $result['tools']=[ordered]@{go=$ctx.Go;goVersion=$ctx.GoVersion;compiler=$ctx.Compiler;cxx=$ctx.CXX;windres=$ctx.Windres;inputs=$toolFiles};$result['childEnvironment']=$ctx.GoEnvironment
  $output=Join-Path $versionRoot ($sourceSHA+'/'+$RunName);New-V3RunDirectory $output (Join-Path $project 'bin')
  $mainDirectory=Join-Path $goWorkRoot 'main-package';[IO.Directory]::CreateDirectory($mainDirectory)|Out-Null
  $sourceMain=Join-Path $project 'cmd/terrain-studio'
  # 主包同样先按路径名排配置；所需Go输入才取得FileInfo，非Go能力检查只看名字。
  $mainPaths=@([IO.Directory]::EnumerateFiles($sourceMain,'*',[IO.SearchOption]::TopDirectoryOnly)|Where-Object {[IO.Path]::GetFileName($_) -ine 'config.json'})
  $sourceNames=@($mainPaths|Where-Object {[IO.Path]::GetExtension($_) -ieq '.go' -and [IO.Path]::GetFileName($_) -notlike '*_test.go'}|ForEach-Object {Get-Item -LiteralPath $_ -Force}|Sort-Object Name)
  if(!$sourceNames.Count -or @($sourceNames|Where-Object {$_.Name -ceq 'main.go'}).Count -ne 1){throw '缺少真实main.go'}
  $unexpected=@($mainPaths|Where-Object {[IO.Path]::GetExtension($_) -ine '.go'});if($unexpected.Count){throw '主包有未支持的非Go输入，须先明确冻结范围'}
  $mainSources=@(foreach($file in $sourceNames){$text=Get-Content -LiteralPath $file.FullName -Raw;if($text -notmatch '(?m)^package main\s*$' -or $text -match '//go:(embed|linkname|cgo_)' -or $text -match '(?m)^\s*(?:import\s+)?"C"\s*$' -or $text -match '"(?:\./|\.\./)'){throw ('主包出现未支持的embed/cgo/相对输入：'+$file.Name)};$sourceFile=Get-V3FileSnapshot $file.FullName;$frozen=Join-Path $mainDirectory $file.Name;Copy-V3NewFile $file.FullName $frozen;[ordered]@{source=$file.FullName;frozen=$frozen;bytes=$sourceFile.bytes;sourceFile=$sourceFile;frozenFile=(Get-V3FileSnapshot $frozen)}})
  $resource=Join-Path $project 'build/windows/version.rc';$resourceText=Get-Content -LiteralPath $resource -Raw
  $resourceVersion=$version.Replace('.',',')+',0'
  if($resourceText -notmatch "FILEVERSION\s+$resourceVersion" -or $resourceText -notmatch "PRODUCTVERSION\s+$resourceVersion" -or
     !$resourceText.Contains('"FileVersion", "'+$version+'\0"') -or !$resourceText.Contains('"ProductVersion", "'+$version+'\0"')){throw 'PE资源版本与应用版本不一致'}
  $resourceFile=Get-V3FileSnapshot $resource;$resourceCopy=Join-Path $output 'version.rc';Copy-V3NewFile $resource $resourceCopy;$resourceCopyFile=Get-V3FileSnapshot $resourceCopy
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
  $loader=@($runtimeBefore.inputs|Where-Object {$_.relativePath -ceq 'vulkan-1.dll'});if(!$loaderVersion -or !$loaderSHA -or !$loaderBytes -or $loader.Count -ne 1 -or $loader[0].bytes -ne [long]$loaderBytes){throw '固定loader声明、大小与实际内嵌清单不符'}
  $loaderPE=Get-V3PE $loader[0].source;if($loaderPE.fixedFileVersion -cne $loaderVersion){throw 'loader实际PE版本与固定元数据不符'}
  # 这里只记录产品既有常量；文件守卫使用内嵌清单元信息与实际 PE 版本，不重算文件摘要。
  $result['vulkanLoader']=[ordered]@{relativePath='vulkan-1.dll';version=$loaderVersion;bytes=$loader[0].bytes;declaredSHA256=$loaderSHA;file=$loader[0]}
  $selectedBefore=@(Get-V3SelectedInputs $ctx $package 'go-dependencies-before');Write-V3NewText (Join-Path $record 'selected-inputs-before.json') ($selectedBefore|ConvertTo-Json -Depth 5)
  $phase='唯一Go编译';$candidate=Join-Path $goWorkRoot 'terrain-studio.compiled.exe';$target=Join-Path $output "terrain-studio-kaiju-v3-$version.exe"
  $ldflags='-linkmode=external';if($Mode -eq 'production'){$ldflags+=' -s -w -H=windowsgui'}
  $arguments=@('build','-trimpath','-buildvcs=false','-ldflags',$ldflags,'-o',$candidate,$package);$build=Invoke-V3Process $ctx $ctx.Go $arguments 'go-build';$result['command']=[ordered]@{executable=$ctx.Go;arguments=$arguments};$result['exitCode']=$build.exitCode
  if($build.exitCode -ne 0){throw "Go构建退出$($build.exitCode)；原日志保持"}
  $phase='CLI与PE身份';$pe=Get-V3PE $candidate
  $fixedVersion="$version.0"
  if($pe.fixedFileVersion -cne $fixedVersion -or $pe.fixedProductVersion -cne $fixedVersion -or $pe.fileVersion -cne $version -or $pe.productVersion -cne $version){throw "实际成品PE版本与应用版本$version不一致"}
  $candidateRuntimePath=Join-Path $goWorkRoot 'terrain-studio-kaiju-v3-runtime';$runtimePath=Join-Path $output 'terrain-studio-kaiju-v3-runtime'
  if((Test-Path -LiteralPath $candidateRuntimePath) -or (Test-Path -LiteralPath $runtimePath)){throw 'CLI版本核验前出现未预期runtime提取'}
  $cli=Invoke-V3Process $ctx $candidate @('--version') 'cli-version';if($cli.exitCode -ne 0 -or $cli.stdout.Trim() -cne "terrain-studio-kaiju-v3 $version" -or (Test-Path -LiteralPath $candidateRuntimePath) -or (Test-Path -LiteralPath $runtimePath)){throw '实际CLI版本或无初始化约定不符'}
  $buildInfo=Invoke-V3Process $ctx $ctx.Go @('version','-m',$candidate) 'go-buildinfo';if($buildInfo.exitCode -ne 0){throw '成品Go buildinfo读取失败'}
  $phase='前后输入守卫';$afterGit=Get-V3GitState $ctx 'after';$afterFiles=@(Get-V3ProductInventory $project);$selectedAfter=@(Get-V3SelectedInputs $ctx $package 'go-dependencies-after')
  $runtimeAfter=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/thirdparty' 'go-runtime-after';$hostAfter=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/internal/nativehost' 'go-host-assets-after'
  $renderAfter=Get-V3EmbedPackage $ctx 'terrainstudiokaijuv3/internal/render' 'go-render-shaders-after'
  Write-V3NewText (Join-Path $record 'product-inputs-after.json') ($afterFiles|ConvertTo-Json -Depth 5);Write-V3NewText (Join-Path $record 'selected-inputs-after.json') ($selectedAfter|ConvertTo-Json -Depth 5)
  $preserved=(Test-V3GitStateEqual $beforeGit $afterGit) -and (Test-V3InventoryEqual $beforeFiles $afterFiles) -and (Test-V3InventoryEqual $selectedBefore $selectedAfter)
  $runtimePreserved=(Test-V3InventoryEqual $runtimeBefore.inputs $runtimeAfter.inputs) -and (@($runtimeBefore.embeddedFiles)-join "`n") -ceq (@($runtimeAfter.embeddedFiles)-join "`n") -and (@($runtimeBefore.embedPatterns)-join "`n") -ceq (@($runtimeAfter.embedPatterns)-join "`n")
  $hostPreserved=(Test-V3InventoryEqual $hostBefore.inputs $hostAfter.inputs) -and (@($hostBefore.embeddedFiles)-join "`n") -ceq (@($hostAfter.embeddedFiles)-join "`n") -and (@($hostBefore.embedPatterns)-join "`n") -ceq (@($hostAfter.embedPatterns)-join "`n")
  $renderPreserved=(Test-V3InventoryEqual $renderBefore.inputs $renderAfter.inputs) -and (@($renderBefore.embeddedFiles)-join "`n") -ceq (@($renderAfter.embeddedFiles)-join "`n") -and (@($renderBefore.embedPatterns)-join "`n") -ceq (@($renderAfter.embedPatterns)-join "`n")
  foreach($entry in $mainSources){Assert-V3FileSnapshot $entry.sourceFile;Assert-V3FileSnapshot $entry.frozenFile;if(!(Test-V3FileBytesEqual $entry.source $entry.frozen)){$preserved=$false}}
  foreach($toolFile in $toolFiles){Assert-V3FileSnapshot $toolFile}
  Assert-V3FileSnapshot $resourceFile;Assert-V3FileSnapshot $resourceCopyFile
  if(!(Test-V3FileBytesEqual $resource $resourceCopy)){$preserved=$false}
  $result.source['after']=$afterGit;$result.source.preserved=$preserved;$runtimeBefore['sourcePreserved']=$runtimePreserved;$hostBefore['sourcePreserved']=$hostPreserved;$result['runtimePackage']=$runtimeBefore;$result['hostAssets']=$hostBefore
  $result['mainPackage']=[ordered]@{path=$package;importPath=$selectedMain.ImportPath;sources=$mainSources;goFiles=@($selectedMain.GoFiles);sysoFiles=@($selectedMain.SysoFiles);sourcePreserved=$preserved};$result['resource']=[ordered]@{source=$resource;frozen=$resourceCopy;sourceFile=$resourceFile;frozenFile=$resourceCopyFile;syso=$syso;sysoFile=(Get-V3FileSnapshot $syso)};$result['buildInfo']=$buildInfo.stdout;$result['cliVersion']=$cli.stdout.Trim()
  $renderBefore['sourcePreserved']=$renderPreserved;$result['renderAssets']=$renderBefore
  if(!$preserved -or !$runtimePreserved -or !$hostPreserved -or !$renderPreserved){throw '源码、gitlink、实际选源或内嵌资源漂移；只保留候选，不发布目标'}
  $phase='CreateNew发布';Copy-V3NewFile $candidate $target
  $artifactFile=Get-V3FileSnapshot $target
  $result['artifact']=[ordered]@{path=$target;bytes=$artifactFile.bytes;lastWriteTimeUtcTicks=$artifactFile.lastWriteTimeUtcTicks;copyComparedByteForByte=$true;pe=$pe;fileVersion=$pe.fileVersion;productVersion=$pe.productVersion};$result.ready=$true;$result.exitCode=0
} catch {$failure=$_;$result.ready=$false;if($result.exitCode -eq 0){$result.exitCode=1};$result['failure']=[ordered]@{stage=$phase;message=$_.Exception.Message}}
finally {$result['finishedUtc']=[DateTime]::UtcNow.ToString('o');Write-V3NewText (Join-Path $record 'build-result.json') ($result|ConvertTo-Json -Depth 12)}
$result|ConvertTo-Json -Depth 12
if($failure){throw $failure}
