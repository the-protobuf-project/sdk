# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore

import google.protobuf.timestamp_pb2 as timestamp_pb2  # type: ignore
import google.type.money_pb2 as money_pb2  # type: ignore


__protobuf__ = proto.module(
    package='acme.orders.v1',
    manifest={
        'Order',
        'CreateOrderRequest',
        'GetOrderRequest',
        'ListOrdersRequest',
        'ListOrdersResponse',
    },
)


class Order(proto.Message):
    r"""An order.

    Attributes:
        name (str):
            The name of the order.
        description (str):
            What was ordered.
        total (google.type.money_pb2.Money):
            What the order costs: a type both this module
            and the billing image contain.
        invoice (str):
            The invoice billing sent for the order: a
            resource of the billing module, which this
            module's files do not import.
        create_time (google.protobuf.timestamp_pb2.Timestamp):
            When the order was placed.
        etag (str):
            The etag of the order (AIP-154).
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    description: str = proto.Field(
        proto.STRING,
        number=2,
    )
    total: money_pb2.Money = proto.Field(
        proto.MESSAGE,
        number=3,
        message=money_pb2.Money,
    )
    invoice: str = proto.Field(
        proto.STRING,
        number=4,
    )
    create_time: timestamp_pb2.Timestamp = proto.Field(
        proto.MESSAGE,
        number=5,
        message=timestamp_pb2.Timestamp,
    )
    etag: str = proto.Field(
        proto.STRING,
        number=6,
    )


class CreateOrderRequest(proto.Message):
    r"""The request of CreateOrder.

    Attributes:
        order (acme_orders._gapic.acme.orders_v1.types.Order):
            The order to create.
        order_id (str):
            The ID of the order, unique among orders.
    """

    order: 'Order' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Order',
    )
    order_id: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetOrderRequest(proto.Message):
    r"""The request of GetOrder.

    Attributes:
        name (str):
            The name of the order.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListOrdersRequest(proto.Message):
    r"""The request of ListOrders.

    Attributes:
        page_size (int):
            The maximum number of orders to return.
        page_token (str):
            The page token of a previous ListOrders call.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListOrdersResponse(proto.Message):
    r"""The response of ListOrders.

    Attributes:
        orders (MutableSequence[acme_orders._gapic.acme.orders_v1.types.Order]):
            The orders.
        next_page_token (str):
            The token of the next page; empty on the
            last.
    """

    @property
    def raw_page(self):
        return self

    orders: MutableSequence['Order'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Order',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
