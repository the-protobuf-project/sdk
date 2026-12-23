# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.nest.v1',
    manifest={
        'Item',
        'GetItemRequest',
        'ListItemsRequest',
        'ListItemsResponse',
        'DeleteItemRequest',
        'ArchiveItemRequest',
        'PreviewItemRequest',
        'PreviewItemResponse',
    },
)


class Item(proto.Message):
    r"""An item.

    Attributes:
        name (str):
            The name of the item.
        title (str):
            The title of the item.
        archived (bool):
            Whether the item is archived.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )
    archived: bool = proto.Field(
        proto.BOOL,
        number=3,
    )


class GetItemRequest(proto.Message):
    r"""The request of GetItem.

    Attributes:
        name (str):
            The name of the item.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListItemsRequest(proto.Message):
    r"""The request of ListItems.

    Attributes:
        page_size (int):
            The most items to return.
        page_token (str):
            A page token from a previous ListItems.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListItemsResponse(proto.Message):
    r"""The response of ListItems.

    Attributes:
        items (MutableSequence[acme_nest._gapic.acme.nest_v1.types.Item]):
            The items.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    items: MutableSequence['Item'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Item',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class DeleteItemRequest(proto.Message):
    r"""The request of DeleteItem.

    Attributes:
        name (str):
            The name of the item.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ArchiveItemRequest(proto.Message):
    r"""The request of ArchiveItem.

    Attributes:
        name (str):
            The name of the item.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class PreviewItemRequest(proto.Message):
    r"""The request of PreviewItem.

    Attributes:
        name (str):
            The name of the item.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class PreviewItemResponse(proto.Message):
    r"""The response of PreviewItem.

    Attributes:
        text (str):
            The preview, as text.
    """

    text: str = proto.Field(
        proto.STRING,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
