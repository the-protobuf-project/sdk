# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.dispatch.v1',
    manifest={
        'AssignTaskRequest',
        'AssignTaskResponse',
    },
)


class AssignTaskRequest(proto.Message):
    r"""The request of AssignTask.

    Attributes:
        robot (str):
            The robot to assign the task to.
    """

    robot: str = proto.Field(
        proto.STRING,
        number=1,
    )


class AssignTaskResponse(proto.Message):
    r"""The response of AssignTask.

    Attributes:
        task_id (str):
            The task's identifier.
    """

    task_id: str = proto.Field(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
