# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.warehouse.v1',
    manifest={
        'Tier',
        'Item',
        'Label',
        'CreateItemRequest',
        'GetItemRequest',
        'ListItemsRequest',
        'ListItemsResponse',
    },
)


class Tier(proto.Enum):
    r"""The tier of an item. Every module declares an enum of this
    name.

    Values:
        TIER_UNSPECIFIED (0):
            Unset.
        STANDARD (1):
            The standard tier.
        PREMIUM (2):
            The premium tier.
    """
    TIER_UNSPECIFIED = 0
    STANDARD = 1
    PREMIUM = 2


class Item(proto.Message):
    r"""An item of the warehouse module.

    Attributes:
        name (str):
            The name of the item.
        display_name (str):
            The display name of the item.
        kind (acme_items._gapic.acme.warehouse_v1.types.Item.Kind):
            The kind of the item.
        detail (acme_items._gapic.acme.warehouse_v1.types.Item.Detail):
            The detail of the item.
        tier (acme_items._gapic.acme.warehouse_v1.types.Tier):
            The tier of the item.
        label (acme_items._gapic.acme.warehouse_v1.types.Label):
            The label on the item.
    """
    class Kind(proto.Enum):
        r"""The kind of an item.

        Values:
            KIND_UNSPECIFIED (0):
                Unset.
            UNIT (1):
                A single unit.
            BUNDLE (2):
                A bundle of units.
        """
        KIND_UNSPECIFIED = 0
        UNIT = 1
        BUNDLE = 2

    class Detail(proto.Message):
        r"""The detail of an item: nested, and named like the nested
        detail of the other modules' items.

        Attributes:
            note (str):
                A note about the item.
        """

        note: str = proto.Field(
            proto.STRING,
            number=1,
        )

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    display_name: str = proto.Field(
        proto.STRING,
        number=2,
    )
    kind: Kind = proto.Field(
        proto.ENUM,
        number=3,
        enum=Kind,
    )
    detail: Detail = proto.Field(
        proto.MESSAGE,
        number=4,
        message=Detail,
    )
    tier: 'Tier' = proto.Field(
        proto.ENUM,
        number=5,
        enum='Tier',
    )
    label: 'Label' = proto.Field(
        proto.MESSAGE,
        number=6,
        message='Label',
    )


class Label(proto.Message):
    r"""A label. Every module declares a message of this name.

    Attributes:
        text (str):
            The text of the label.
    """

    text: str = proto.Field(
        proto.STRING,
        number=1,
    )


class CreateItemRequest(proto.Message):
    r"""The request of CreateItem.

    Attributes:
        parent (str):
            The parent of the items: ``warehouses/{warehouse}``.
        item (acme_items._gapic.acme.warehouse_v1.types.Item):
            The item to create.
        item_id (str):
            The ID of the item, unique among its
            siblings.
    """

    parent: str = proto.Field(
        proto.STRING,
        number=1,
    )
    item: 'Item' = proto.Field(
        proto.MESSAGE,
        number=2,
        message='Item',
    )
    item_id: str = proto.Field(
        proto.STRING,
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
        parent (str):
            The parent of the items: ``warehouses/{warehouse}``.
        page_size (int):
            The maximum number of items to return.
        page_token (str):
            The page token of a previous ListItems call.
    """

    parent: str = proto.Field(
        proto.STRING,
        number=1,
    )
    page_size: int = proto.Field(
        proto.INT32,
        number=2,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=3,
    )


class ListItemsResponse(proto.Message):
    r"""The response of ListItems.

    Attributes:
        items (MutableSequence[acme_items._gapic.acme.warehouse_v1.types.Item]):
            The items.
        next_page_token (str):
            The token of the next page; empty on the
            last.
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


__all__ = tuple(sorted(__protobuf__.manifest))
