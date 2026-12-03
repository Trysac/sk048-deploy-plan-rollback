# POSIX awk validator for deploy-plan-rollback Lite (SK048-R01, SK048-R02, SK048-R04)
BEGIN {
    if (ARGC < 2) {
        print "usage: awk -f check.awk <deploy-plan.yaml>" > "/dev/stderr"
        exit 2
    }
    section = ""
    rb_present = 0
    rb_line = 1
    rb_cond = ""
    rb_thresh = ""
    rb_cmd = ""
    step_count = 0
    gate_count = 0
    findings = 0
    valid_keys = 0
}

{
    file = FILENAME
    line = $0
    sub(/\r$/, "", line)
    trimmed = line
    sub(/^[ ]+/, "", trimmed)
    sub(/[ ]+$/, "", trimmed)
    if (trimmed == "" || substr(trimmed, 1, 1) == "#" || trimmed == "---") {
        next
    }
    indent = index(line, substr(trimmed, 1, 1)) - 1

    if (indent == 0) {
        if (index(trimmed, ":") == 0) {
            printf "%s:%d: syntax error: expected key: value\n", file, FNR > "/dev/stderr"
            exit 2
        }
        split(trimmed, kv, ":")
        key = kv[1]
        if (key == "service" || key == "strategy" || key == "owner" || key == "channel") {
            valid_keys = 1
            section = ""
        } else if (key == "steps") {
            valid_keys = 1
            section = "steps"
        } else if (key == "gates") {
            valid_keys = 1
            section = "gates"
        } else if (key == "rollback") {
            valid_keys = 1
            section = "rollback"
            rb_present = 1
            rb_line = FNR
        } else if (key == "migrations") {
            valid_keys = 1
            section = "migrations"
        } else {
            section = "other"
        }
        next
    }

    if (section == "rollback") {
        val = trimmed
        sub(/^[^:]+:[ ]*/, "", val)
        gsub(/^"|"$/, "", val)
        gsub(/^'|'$/, "", val)
        if (trimmed ~ /^condition:/) rb_cond = val
        if (trimmed ~ /^threshold:/) rb_thresh = val
        if (trimmed ~ /^command:/) rb_cmd = val
    } else if (section == "steps") {
        if (substr(trimmed, 1, 1) == "-") {
            step_count++
            step_line[step_count] = FNR
            step_bake[step_count] = ""
            sub(/^-[ ]*/, "", trimmed)
        }
        if (trimmed ~ /^bake:/) {
            val = trimmed
            sub(/^bake:[ ]*/, "", val)
            gsub(/^"|"$/, "", val)
            gsub(/^'|'$/, "", val)
            step_bake[step_count] = val
        }
    } else if (section == "gates") {
        if (substr(trimmed, 1, 1) == "-") {
            gate_count++
            gate_line[gate_count] = FNR
            gate_metric[gate_count] = ""
            gate_thresh[gate_count] = ""
            sub(/^-[ ]*/, "", trimmed)
        }
        if (trimmed ~ /^metric:/) {
            val = trimmed
            sub(/^metric:[ ]*/, "", val)
            gsub(/^"|"$/, "", val)
            gsub(/^'|'$/, "", val)
            gate_metric[gate_count] = val
        }
        if (trimmed ~ /^threshold:/) {
            val = trimmed
            sub(/^threshold:[ ]*/, "", val)
            gsub(/^"|"$/, "", val)
            gsub(/^'|'$/, "", val)
            gate_thresh[gate_count] = val
        }
    }
}

END {
    if (valid_keys == 0 && ARGC >= 2) {
        exit 2
    }
    if (rb_present == 0 || rb_cond == "" || rb_thresh == "" || rb_cmd == "") {
        printf "%s:%d: SK048-R01 missing explicit rollback criteria (condition, threshold, command)\n", file, rb_line
        findings++
    }
    if (gate_count == 0) {
        printf "%s:1: SK048-R02 no metric gates defined\n", file
        findings++
    } else {
        for (i = 1; i <= gate_count; i++) {
            if (gate_metric[i] == "" || gate_thresh[i] == "") {
                printf "%s:%d: SK048-R02 gate #%d missing metric or threshold\n", file, gate_line[i], i
                findings++
            }
        }
    }
    if (step_count == 0) {
        printf "%s:1: SK048-R04 no traffic steps with bake time defined\n", file
        findings++
    } else {
        for (i = 1; i <= step_count; i++) {
            b = step_bake[i]
            if (b == "" || b == "0" || b == "0s" || b == "0m" || b == "none") {
                printf "%s:%d: SK048-R04 step #%d missing positive bake observation time\n", file, step_line[i], i
                findings++
            }
        }
    }
    if (findings > 0) {
        exit 1
    }
    exit 0
}
