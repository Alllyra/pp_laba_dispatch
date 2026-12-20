$ErrorActionPreference = 'Stop'
$oldEncoding = [Console]::OutputEncoding
Push-Location $PSScriptRoot

function Invoke-DemoContainer {
    docker compose -p dispatch-demo exec -T @args
    if ($LASTEXITCODE -ne 0) { throw "Docker: $args" }
}

function Invoke-Api($method, $path, $data) {
    $options = @{
        Uri = "http://127.0.0.1:8080/api/$path"
        Method = $method
        WebSession = $session
        TimeoutSec = 10
        UseBasicParsing = $true
    }
    if ($data) {
        $options.Body = $data | ConvertTo-Json -Compress
        $options.ContentType = 'application/json'
    }
    if ($path -ne 'state') { Write-Host "[REST] $method /api/$path" }
    $response = Invoke-WebRequest @options
    [Text.Encoding]::UTF8.GetString($response.RawContentStream.ToArray()) | ConvertFrom-Json
}

function Show-Query($database, $sql, $expected) {
    Write-Host "[SQL] $database > $sql" -ForegroundColor Cyan
    $rows = Invoke-DemoContainer postgres psql -U sdn_admin -d $database -X -A -P footer=off -v ON_ERROR_STOP=1 -c $sql
    $rows | Out-Host
    if ((($rows | Select-Object -Skip 1) -join ',') -cne $expected) {
        throw "Ожидалось: $expected"
    }
}

function Get-RedisHits {
    $line = Invoke-DemoContainer redis redis-cli INFO stats | Where-Object { $_ -like 'keyspace_hits:*' }
    [long]($line.Split(':')[1])
}

try {
    [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
    Write-Host 'Запуск Dispatch в отдельном окружении dispatch-demo'
    '{"services":{"incident":{"environment":{"DEEPSEEK_API_KEY":""}}}}' | docker compose -p dispatch-demo -f compose.yaml -f - up -d --build --wait --wait-timeout 150
    if ($LASTEXITCODE -ne 0) { throw 'Проверьте Docker Desktop, .env и свободные порты.' }

    $session = New-Object Microsoft.PowerShell.Commands.WebRequestSession
    $login = 'demo_' + [guid]::NewGuid().ToString('N').Substring(0,10)
    $null = Invoke-Api POST register @{Login=$login; Password=[guid]::NewGuid().ToString('N')}
    Show-Query incidents_db "SELECT login FROM dispatchers WHERE login='$login'" $login

    $key = "heroes:${login}:0"
    $roster = Invoke-Api GET heroes
    Write-Host "[Redis] GET $key" -ForegroundColor Cyan
    $cached = Invoke-DemoContainer redis redis-cli --raw GET $key | ConvertFrom-Json
    $ttl = [int](Invoke-DemoContainer redis redis-cli TTL $key)
    $cached.Heroes | Format-Table id,name,power | Out-Host
    if ($cached.Heroes.Count -ne 8 -or $ttl -le 0 -or ($cached.Heroes.id -join ',') -ne ($roster.Heroes.id -join ',')) {
        throw 'Кеш не совпал с ответом API'
    }
    $before = Get-RedisHits
    $null = Invoke-Api GET heroes
    $after = Get-RedisHits
    Write-Host "TTL = $ttl сек. Попадания в кеш: $before -> $after"
    if ($after -le $before) { throw 'Повторный запрос не прочитал кеш' }

    $offsets = @{}
    $broker = 'localhost:29092'
    $positions = Invoke-DemoContainer kafka /opt/kafka/bin/kafka-get-offsets.sh --bootstrap-server $broker --topic 'mission[.].*'
    foreach ($line in $positions) {
        if ($line -match '^(mission[.]\w+):0:(\d+)$') { $offsets[$Matches[1]] = $Matches[2] }
    }
    if ($offsets.Count -ne 3) { throw 'Не найдены три топика Kafka' }

    $null = Invoke-Api POST shift/start
    $call = (Invoke-Api GET state).Shift.Calls[0]
    $id = $call.ID
    if ($id -notmatch '^[a-f0-9-]{36}$') { throw 'Не получен ID вызова' }
    Write-Host "Вызов $id — $($call.Title)"
    $null = Invoke-Api POST "calls/$id/assign" @{IDs=@(1,2,3)}
    Show-Query incidents_db "SELECT status,hero_id FROM calls JOIN call_heroes ON calls.id=call_id WHERE calls.id='$id' ORDER BY hero_id" 'running|1,running|2,running|3'
    $null = Invoke-Api POST shift/end
    Write-Host 'Смена завершается. Ждём результат миссии (20–40 сек.)'
    $deadline = (Get-Date).AddSeconds(60)
    do {
        Start-Sleep 1
        $state = Invoke-Api GET state
        $result = $state.Shift.Calls | Where-Object ID -eq $id
        if ((Get-Date) -gt $deadline) { throw 'Истекло время ожидания миссии' }
    } until ($state.Shift.Status -eq 'closed')

    $status = $result.Status
    if ($status -notin 'completed','failed') { throw "Неожиданный результат: $status" }
    $topic = "mission.$status"
    $offset = $offsets[$topic]
    Write-Host "[Kafka] $topic, partition 0, offset $offset" -ForegroundColor Cyan
    $raw = Invoke-DemoContainer kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server $broker --topic $topic --partition 0 --offset $offset --max-messages 1 --timeout-ms 15000
    Write-Host $raw
    $event = $raw | ConvertFrom-Json
    $xp = $result.XP
    if ($event.ID -ne $id -or $event.Owner -ne $login -or $event.Status -ne $status -or $event.XP -ne $xp -or ($event.Team -join ',') -ne '1,2,3') {
        throw 'Сообщение Kafka не совпало с миссией'
    }
    $deadline = (Get-Date).AddSeconds(25)
    do {
        $history = (Invoke-Api GET statistics).History
        $team = (Invoke-Api GET heroes).Heroes | Where-Object { $_.id -in 1,2,3 -and $_.xp -eq $xp -and !$_.mission }
        if ((Get-Date) -gt $deadline) { throw 'Сервисы не обработали событие Kafka' }
        if ($history.ID -contains $id -and $team.Count -eq 3) { break }
        Start-Sleep 1
    } while ($true)
    Show-Query statistics_db "SELECT event_id,status,xp FROM mission_events WHERE owner='$login' AND event_id='$id'" "$id|$status|$xp"
    Show-Query heroes_db "SELECT id,xp,mission FROM heroes WHERE owner='$login' AND id IN (1,2,3) ORDER BY id" "1|$xp|,2|$xp|,3|$xp|"
    $null = Invoke-Api POST logout
    Write-Host "[OK] PostgreSQL, Redis и Kafka проверены. Результат миссии: $status" -ForegroundColor Green
} catch {
    Write-Host "[ОШИБКА] $($_.Exception.Message) $($_.ErrorDetails.Message)" -ForegroundColor Red
    exit 1
} finally {
    [Console]::OutputEncoding = $oldEncoding
    Pop-Location
}

