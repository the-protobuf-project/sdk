# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore

import google.type.date_pb2 as date_pb2  # type: ignore
import google.type.money_pb2 as money_pb2  # type: ignore


__protobuf__ = proto.module(
    package='acme.billing.v1',
    manifest={
        'Invoice',
        'CreateInvoiceRequest',
        'GetInvoiceRequest',
        'ListInvoicesRequest',
        'ListInvoicesResponse',
        'PayInvoiceRequest',
    },
)


class Invoice(proto.Message):
    r"""An invoice.

    Attributes:
        name (str):
            The name of the invoice.
        amount (google.type.money_pb2.Money):
            What the invoice asks for.
        due_date (google.type.date_pb2.Date):
            The day the invoice falls due.
        state (acme_orders._gapic.acme.billing_v1.types.Invoice.State):
            The state of the invoice.
    """
    class State(proto.Enum):
        r"""The state of an invoice.

        Values:
            STATE_UNSPECIFIED (0):
                Unset.
            OPEN (1):
                Waiting for payment.
            PAID (2):
                Paid in full.
        """
        STATE_UNSPECIFIED = 0
        OPEN = 1
        PAID = 2

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    amount: money_pb2.Money = proto.Field(
        proto.MESSAGE,
        number=2,
        message=money_pb2.Money,
    )
    due_date: date_pb2.Date = proto.Field(
        proto.MESSAGE,
        number=3,
        message=date_pb2.Date,
    )
    state: State = proto.Field(
        proto.ENUM,
        number=4,
        enum=State,
    )


class CreateInvoiceRequest(proto.Message):
    r"""The request of CreateInvoice.

    Attributes:
        invoice (acme_orders._gapic.acme.billing_v1.types.Invoice):
            The invoice to create.
        invoice_id (str):
            The ID of the invoice, unique among invoices.
    """

    invoice: 'Invoice' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Invoice',
    )
    invoice_id: str = proto.Field(
        proto.STRING,
        number=2,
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


class ListInvoicesRequest(proto.Message):
    r"""The request of ListInvoices.

    Attributes:
        page_size (int):
            The maximum number of invoices to return.
        page_token (str):
            The page token of a previous ListInvoices
            call.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListInvoicesResponse(proto.Message):
    r"""The response of ListInvoices.

    Attributes:
        invoices (MutableSequence[acme_orders._gapic.acme.billing_v1.types.Invoice]):
            The invoices.
        next_page_token (str):
            The token of the next page; empty on the
            last.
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


class PayInvoiceRequest(proto.Message):
    r"""The request of PayInvoice.

    Attributes:
        name (str):
            The name of the invoice to pay.
        amount (google.type.money_pb2.Money):
            The amount paid.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    amount: money_pb2.Money = proto.Field(
        proto.MESSAGE,
        number=2,
        message=money_pb2.Money,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
