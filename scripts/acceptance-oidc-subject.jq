def fail: error("GitHub OIDC token does not have the required run-specific subject");

(.value | split(".")) as $token
| if ($token | length) != 3 then fail else $token[1] end
| gsub("-"; "+")
| gsub("_"; "/")
| @base64d
| fromjson
| ("repository_id:" + $repository_id + ":run_id:" + $run_id + ":run_attempt:" + $run_attempt) as $suffix
| if .repository_id == $repository_id and .run_id == $run_id and .run_attempt == $run_attempt
    and (.sub | test("^repo:[^:]+:" + $suffix + "$"))
    and ($repository_id | test("^[0-9]+$")) and ($run_id | test("^[0-9]+$"))
    and ($run_attempt | test("^[0-9]+$"))
  then .sub else fail end
