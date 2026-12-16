$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
function Invoke-SdnProbe {
    $result = docker compose exec -T @args
    if ($LASTEXITCODE -ne 0) { throw "Command failed in $($args[0])" }
    return $result
}
try {
    foreach ($db in 'heroes_db','incidents_db','statistics_db') {
        $value = Invoke-SdnProbe postgres psql -XAt -U sdn_admin -d $db -c 'SELECT current_database()'
        if ($value -ne $db) { throw "Database check failed for $db" }
        Write-Output "PostgreSQL OK ($db)"
    }
    $id = [Guid]::NewGuid().ToString('N')
    $key = "sdn:probe:$id"
    $null = Invoke-SdnProbe redis redis-cli SET $key $id EX 60
    if ((Invoke-SdnProbe redis redis-cli GET $key) -ne $id) { throw 'Redis read failed' }
    $null = Invoke-SdnProbe redis redis-cli DEL $key
    Write-Output 'Redis OK'
    $topics = Invoke-SdnProbe kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:29092 --list
    foreach ($topic in 'mission.completed','mission.failed','mission.cancelled') {
        if ($topic -notin $topics) { throw "Missing topic $topic" }
    }
    $probe = "sdn-probe-$id"
    $null = Invoke-SdnProbe kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:29092 --create --topic $probe --partitions 1 --replication-factor 1
    try {
        $id | docker compose exec -T kafka /opt/kafka/bin/kafka-console-producer.sh --bootstrap-server kafka:29092 --topic $probe
        if ($LASTEXITCODE -ne 0) { throw 'Kafka publish failed' }
        $msg = Invoke-SdnProbe kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server kafka:29092 --topic $probe --partition 0 --offset earliest --max-messages 1 --timeout-ms 20000
        if ("$msg".Trim() -ne $id) { throw 'Kafka value mismatch' }
        Write-Output 'Kafka OK (3 mission topics and test message)'
    } finally {
        $null = Invoke-SdnProbe kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:29092 --delete --topic $probe
    }
} finally { Pop-Location }
