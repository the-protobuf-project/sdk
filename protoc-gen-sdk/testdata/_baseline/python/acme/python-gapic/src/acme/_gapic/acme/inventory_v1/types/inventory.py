# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.inventory.v1',
    manifest={
        'CountStockRequest',
        'CountStockResponse',
        'Label',
    },
)


class CountStockRequest(proto.Message):
    r"""The request of CountStock.

    Attributes:
        title (str):
            The title to count.
    """

    title: str = proto.Field(
        proto.STRING,
        number=1,
    )


class CountStockResponse(proto.Message):
    r"""The response of CountStock.

    Attributes:
        count (int):
            How many copies are in stock.
        label (acme._gapic.acme.inventory_v1.types.Label):
            The label the title is counted under.
    """

    count: int = proto.Field(
        proto.INT64,
        number=1,
    )
    label: 'Label' = proto.Field(
        proto.MESSAGE,
        number=2,
        message='Label',
    )


class Label(proto.Message):
    r"""A label, as the inventory knows it.

    Attributes:
        code (str):
            The label's code.
    """

    code: str = proto.Field(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
