# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.catalog.v1',
    manifest={
        'Product',
        'Order',
        'Invoice',
        'Rate',
        'Event',
        'Alert',
        'GetProductRequest',
        'GetOrderRequest',
        'GetInvoiceRequest',
        'GetRateRequest',
        'GetEventRequest',
        'ListProductsRequest',
        'ListProductsResponse',
        'ListOrdersRequest',
        'ListOrdersResponse',
        'ListInvoicesRequest',
        'ListInvoicesResponse',
        'ListRatesRequest',
        'ListRatesResponse',
        'ListEventsRequest',
        'ListEventsResponse',
    },
)


class Product(proto.Message):
    r"""A product.

    Attributes:
        name (str):
            The name of the product.
        title (str):
            The title of the product.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Order(proto.Message):
    r"""A order.

    Attributes:
        name (str):
            The name of the order.
        title (str):
            The title of the order.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Invoice(proto.Message):
    r"""A invoice.

    Attributes:
        name (str):
            The name of the invoice.
        title (str):
            The title of the invoice.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Rate(proto.Message):
    r"""A rate.

    Attributes:
        name (str):
            The name of the rate.
        title (str):
            The title of the rate.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Event(proto.Message):
    r"""A event.

    Attributes:
        name (str):
            The name of the event.
        title (str):
            The title of the event.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Alert(proto.Message):
    r"""A notice raised with events. It is not a resource.

    Attributes:
        text (str):
            The text of the alert.
    """

    text: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetProductRequest(proto.Message):
    r"""The request of GetProduct.

    Attributes:
        name (str):
            The name of the product.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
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


class GetInvoiceRequest(proto.Message):
    r"""The request of GetInvoice.

    Attributes:
        name (str):
            The name of the invoice.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetRateRequest(proto.Message):
    r"""The request of GetRate.

    Attributes:
        name (str):
            The name of the rate.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetEventRequest(proto.Message):
    r"""The request of GetEvent.

    Attributes:
        name (str):
            The name of the event.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListProductsRequest(proto.Message):
    r"""The request of ListProducts: the AIP-158 names.

    Attributes:
        page_size (int):
            The most products to return.
        page_token (str):
            A page token from a previous ListProducts.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListProductsResponse(proto.Message):
    r"""The response of ListProducts.

    Attributes:
        products (MutableSequence[acme_catalog._gapic.acme.catalog_v1.types.Product]):
            The products.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    products: MutableSequence['Product'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Product',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListOrdersRequest(proto.Message):
    r"""The request of ListOrders: the page size is max_results.

    Attributes:
        max_results (int):
            The most orders to return.
        page_token (str):
            A page token from a previous ListOrders.
    """

    max_results: int = proto.Field(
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
        orders (MutableSequence[acme_catalog._gapic.acme.catalog_v1.types.Order]):
            The orders.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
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


class ListInvoicesRequest(proto.Message):
    r"""The request of ListInvoices: the page size is unsigned.

    Attributes:
        page_size (int):
            The most invoices to return.
        page_token (str):
            A page token from a previous ListInvoices.
    """

    page_size: int = proto.Field(
        proto.UINT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListInvoicesResponse(proto.Message):
    r"""The response of ListInvoices.

    Attributes:
        invoices (MutableSequence[acme_catalog._gapic.acme.catalog_v1.types.Invoice]):
            The invoices.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    invoices: MutableSequence['Invoice'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Invoice',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListRatesRequest(proto.Message):
    r"""The request of ListRates.

    Attributes:
        page_size (int):
            The most rates to return.
        page_token (str):
            A page token from a previous ListRates.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListRatesResponse(proto.Message):
    r"""The response of ListRates: the items are a map.

    Attributes:
        rates (MutableMapping[str, acme_catalog._gapic.acme.catalog_v1.types.Rate]):
            The rates, by currency code.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    rates: MutableMapping[str, 'Rate'] = proto.MapField(
        proto.STRING,
        proto.MESSAGE,
        number=1,
        message='Rate',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListEventsRequest(proto.Message):
    r"""The request of ListEvents.

    Attributes:
        page_size (int):
            The most events to return.
        page_token (str):
            A page token from a previous ListEvents.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListEventsResponse(proto.Message):
    r"""The response of ListEvents: two repeated fields, so no one of
    them is the items.

    Attributes:
        events (MutableSequence[acme_catalog._gapic.acme.catalog_v1.types.Event]):
            The events.
        alerts (MutableSequence[acme_catalog._gapic.acme.catalog_v1.types.Alert]):
            The alerts raised with the events.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    events: MutableSequence['Event'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Event',
    )
    alerts: MutableSequence['Alert'] = proto.RepeatedField(
        proto.MESSAGE,
        number=2,
        message='Alert',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=3,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
