import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
	chmodSync,
	copyFileSync,
	mkdirSync,
	mkdtempSync,
	readFileSync,
	rmSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

const root = resolve(".");
function runCleanup(extra = {}) {
	const dir = mkdtempSync(join(tmpdir(), "acceptance-cleanup-"));
	try {
		const bin = join(dir, "bin");
		mkdirSync(bin);
		mkdirSync(join(dir, "scripts"));
		mkdirSync(join(dir, "tests/acceptance/aws/instances/.terraform"), {
			recursive: true,
		});
		for (const name of ["aws", "terraform"]) {
			copyFileSync(
				join(root, "tests/acceptance/aws/testdata", name),
				join(bin, name),
			);
			chmodSync(join(bin, name), 0o700);
		}
		for (const name of [
			"acceptance-instance-ids.jmespath",
			"acceptance-aws-account.jmespath",
		]) {
			copyFileSync(join(root, "scripts", name), join(dir, "scripts", name));
		}
		const calls = join(dir, "calls");
		const result = spawnSync(
			"sh",
			[join(root, "scripts/acceptance-cleanup.sh")],
			{
				cwd: dir,
				encoding: "utf8",
				env: {
					...process.env,
					PATH: `${bin}:${process.env.PATH}`,
					MOCK_CALLS: calls,
					TF_VAR_run_id: "run-test",
					ACCEPTANCE_VPC_ID: "vpc-test",
					TF_VAR_account_id: "account-test",
					...extra,
				},
			},
		);
		let output = "";
		try {
			output = readFileSync(calls, "utf8");
		} catch (error) {
			if (error.code !== "ENOENT") throw error;
		}
		return { status: result.status, calls: output };
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

test("cleans tagged instances even when Terraform destroy fails", () => {
	const result = runCleanup({
		MOCK_TERRAFORM_FAILURE: "1",
		MOCK_INSTANCES: "i-test",
	});
	assert.equal(result.status, 1);
	assert.match(result.calls, /Name=vpc-id,Values=vpc-test/);
	assert.match(result.calls, /Name=tag:RunId,Values=run-test/);
	assert.match(result.calls, /Name=tag:AcceptanceVpc,Values=vpc-test/);
	assert.match(result.calls, /terminate-instances --instance-ids i-test/);
	assert.match(result.calls, /wait instance-terminated --instance-ids i-test/);
});

test("tag-only cleanup does not touch local Terraform state", () => {
	const result = runCleanup({
		ACCEPTANCE_TAG_CLEANUP_ONLY: "1",
		MOCK_TERRAFORM_FAILURE: "1",
		MOCK_INSTANCES: "i-test",
	});
	assert.equal(result.status, 0);
	assert.doesNotMatch(result.calls, /terraform/);
	assert.match(result.calls, /terminate-instances --instance-ids i-test/);
});

test("does not terminate when no instances are found or the lookup fails", () => {
	for (const env of [{}, { MOCK_DESCRIBE_FAILURE: "1" }]) {
		const result = runCleanup(env);
		assert.equal(result.status, env.MOCK_DESCRIBE_FAILURE ? 1 : 0);
		assert.doesNotMatch(result.calls, /terminate-instances/);
	}
});

test("rejects a missing run identifier before contacting AWS", () => {
	const result = runCleanup({ TF_VAR_run_id: "" });
	assert.notEqual(result.status, 0);
	assert.equal(result.calls, "");
});

test("rejects credentials for a different account before destruction", () => {
	const result = runCleanup({ MOCK_ACCOUNT: "other-account" });
	assert.notEqual(result.status, 0);
	assert.doesNotMatch(
		result.calls,
		/terraform|describe-instances|terminate-instances/,
	);
});
