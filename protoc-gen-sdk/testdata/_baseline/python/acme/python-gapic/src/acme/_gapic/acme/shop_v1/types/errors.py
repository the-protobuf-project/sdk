# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.shop.v1',
    manifest={
        'ErrorReason',
    },
)


class ErrorReason(proto.Enum):
    r"""The reasons the shop returns: google.rpc.ErrorInfo reasons
    (AIP-193) in the shop.acme.example domain.

    Values:
        ERROR_REASON_UNSPECIFIED (0):
            Unset; never returned.
        ERROR_REASON_BOOK_LENT (1):
            The book is lent out.
        ERROR_REASON_SHELF_FULL (2):
            The shelf is full.
    """
    _pb_options = {}
    ERROR_REASON_UNSPECIFIED = 0
    ERROR_REASON_BOOK_LENT = 1
    ERROR_REASON_SHELF_FULL = 2


__all__ = tuple(sorted(__protobuf__.manifest))
