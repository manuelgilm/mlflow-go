#!/usr/bin/env python3
"""Seed an MLflow tracking server with fixed fixtures for the contract test.

Creates one experiment, one run (with metrics, a param and a tag), a registered
model with a version carrying the `mlflow.prompt.text` tag and a "prod" alias,
and a best-effort trace.

Usage:
    python scripts/seed_mlflow.py --tracking-uri http://127.0.0.1:5055

Environment:
    MLFLOW_TRACKING_URI   defaults to http://localhost:5000
"""

import argparse
import os
import sys

os.environ.setdefault("MLFLOW_DISABLE_AGENT_HINT", "1")
os.environ.setdefault("MLFLOW_SUPPRESS_PRINTING_URL_TO_STDOUT", "1")

import mlflow
import mlflow.pyfunc
from mlflow import MlflowClient

EXPERIMENT = "mlflow-go-contract"
RUN_NAME = "contract-run"
MODEL_NAME = "mlflow-go-prompt"
MODEL_ALIAS = "prod"
PROMPT_TEXT = "Say hello, world!"


class EchoModel(mlflow.pyfunc.PythonModel):
    """A trivial model so the run has a model artifact to register."""

    def predict(self, context, model_input):
        return model_input


def seed_trace():
    """Best-effort trace; the tracing API has moved across 3.x releases."""
    try:
        @mlflow.trace(name="contract-trace")
        def traced(x: int) -> int:
            return x + 1

        traced(41)
        print("trace: seeded")
        return True
    except Exception as exc:  # noqa: BLE001 - one readable line beats a traceback
        print(f"trace: skipped ({exc})")
        return False


def seed(tracking_uri):
    mlflow.set_tracking_uri(tracking_uri)
    exp = mlflow.set_experiment(EXPERIMENT)
    print(f"experiment: {EXPERIMENT} id={exp.experiment_id}")

    with mlflow.start_run(run_name=RUN_NAME) as run:
        mlflow.log_param("model", "logreg")
        mlflow.log_metric("accuracy", 0.95)
        mlflow.log_metric("loss", 0.1)
        mlflow.set_tag("team", "contract")
        mlflow.pyfunc.log_model("model", python_model=EchoModel())

    print(f"run: {RUN_NAME} id={run.info.run_id}")

    result = mlflow.register_model(f"runs:/{run.info.run_id}/model", MODEL_NAME)
    version = result.version
    print(f"model: {MODEL_NAME} version={version}")

    client = MlflowClient()
    client.set_model_version_tag(MODEL_NAME, version, "mlflow.prompt.text", PROMPT_TEXT)
    client.set_model_version_tag(MODEL_NAME, version, "mlflow.prompt.is_prompt", "true")
    client.set_registered_model_alias(MODEL_NAME, MODEL_ALIAS, version)
    print(f"alias: {MODEL_ALIAS} -> {version}")

    seeded_trace = seed_trace()

    print("\nseeded:")
    print(f"  experiment = {EXPERIMENT}")
    print(f"  run        = {RUN_NAME}")
    print(f"  model      = {MODEL_NAME} @ {MODEL_ALIAS}")
    print(f"  trace      = {'yes' if seeded_trace else 'no'}")


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument(
        "--tracking-uri",
        default=os.environ.get("MLFLOW_TRACKING_URI", "http://localhost:5000"),
        help="tracking server to seed (default: %(default)s)",
    )
    args = parser.parse_args()

    try:
        seed(args.tracking_uri)
    except Exception as exc:  # noqa: BLE001
        print(f"\nseeding failed: {exc}\nIs the server up?", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
