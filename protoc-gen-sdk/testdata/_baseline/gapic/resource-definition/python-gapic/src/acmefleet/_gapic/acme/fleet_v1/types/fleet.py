# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.fleet.v1',
    manifest={
        'Robot',
        'GetRobotRequest',
    },
)


class Robot(proto.Message):
    r"""A robot.

    Attributes:
        name (str):
            The robot's resource name.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetRobotRequest(proto.Message):
    r"""The request of GetRobot.

    Attributes:
        name (str):
            The robot's resource name.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
