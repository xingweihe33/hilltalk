$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:8080/api/v1'
$session = New-Object Microsoft.PowerShell.Commands.WebRequestSession
$null = Invoke-RestMethod -WebSession $session -Method Post -Uri "$base/auth/login" -ContentType 'application/json; charset=utf-8' -Body (@{
  username = '202300450154'; password = '202300450154'
} | ConvertTo-Json)
$csrf = ($session.Cookies.GetCookies([Uri]$base) | Where-Object Name -eq 'hilltalk_csrf').Value
if (-not $csrf) { throw 'Login did not set the CSRF cookie' }
$headers = @{ 'X-CSRF-Token' = $csrf }
$me = Invoke-RestMethod -WebSession $session -Uri "$base/users/me"
$posts = Invoke-RestMethod -WebSession $session -Uri "$base/posts"
if (-not $posts -or -not $me.profile.nickname -or $me.role -ne 'admin') { throw 'Authenticated reads failed' }
$null = Invoke-RestMethod -WebSession $session -Uri "$base/admin/reports"
$null = Invoke-RestMethod -WebSession $session -Uri "$base/admin/actions"
$post = $posts[0]
$initialLiked = [bool]$post.liked
$initialLikes = [int]$post.likes
try {
  $null = Invoke-RestMethod -WebSession $session -Method Post -Uri "$base/posts/$($post.id)/like"
  throw 'Write without CSRF token unexpectedly succeeded'
} catch {
  if ($_.Exception.Response.StatusCode.value__ -ne 403) { throw }
}
$null = Invoke-RestMethod -WebSession $session -Method Post -Uri "$base/posts/$($post.id)/like" -Headers $headers
$restored = Invoke-RestMethod -WebSession $session -Method Post -Uri "$base/posts/$($post.id)/like" -Headers $headers
if ([bool]$restored.liked -ne $initialLiked -or [int]$restored.likes -ne $initialLikes) { throw 'Like rollback verification failed' }
$null = Invoke-RestMethod -WebSession $session -Method Post -Uri "$base/auth/logout" -Headers $headers
Write-Host "PASS: cookie login, CSRF rejection, protected reads, admin authorization, reversible like, logout (post=$($post.id))"
