# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore

from acme_parcels._gapic.acme.common_v1.types import measures


__protobuf__ = proto.module(
    package='acme.parcels.v1',
    manifest={
        'Parcel',
        'CreateParcelRequest',
        'GetParcelRequest',
        'ListParcelsRequest',
        'ListParcelsResponse',
    },
)


class Parcel(proto.Message):
    r"""A parcel.

    Attributes:
        name (str):
            The name of the parcel.
        weight (acme_parcels._gapic.acme.common_v1.types.Weight):
            How much the parcel weighs: a documented
            message of another package.
        billing_unit (acme_parcels._gapic.acme.common_v1.types.Unit):
            The unit the parcel is billed in: a
            documented enum of another package.
        weight_tolerance (acme_parcels._gapic.acme.common_v1.types.Weight.Tolerance):
            The tolerance of the weight: a message nested
            in a documented message.
        item_weights (MutableSequence[acme_parcels._gapic.acme.common_v1.types.Weight]):
            The weights of the parcel's items.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    weight: measures.Weight = proto.Field(
        proto.MESSAGE,
        number=2,
        message=measures.Weight,
    )
    billing_unit: measures.Unit = proto.Field(
        proto.ENUM,
        number=3,
        enum=measures.Unit,
    )
    weight_tolerance: measures.Weight.Tolerance = proto.Field(
        proto.MESSAGE,
        number=4,
        message=measures.Weight.Tolerance,
    )
    item_weights: MutableSequence[measures.Weight] = proto.RepeatedField(
        proto.MESSAGE,
        number=5,
        message=measures.Weight,
    )


class CreateParcelRequest(proto.Message):
    r"""The request of CreateParcel.

    Attributes:
        parcel (acme_parcels._gapic.acme.parcels_v1.types.Parcel):
            The parcel to create.
        parcel_id (str):
            The ID of the parcel, unique among its
            siblings.
    """

    parcel: 'Parcel' = proto.Field(
        proto.MESSAGE,
        number=1,
        message='Parcel',
    )
    parcel_id: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetParcelRequest(proto.Message):
    r"""The request of GetParcel.

    Attributes:
        name (str):
            The name of the parcel.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListParcelsRequest(proto.Message):
    r"""The request of ListParcels.

    Attributes:
        page_size (int):
            The maximum number of parcels to return.
        page_token (str):
            The page token of a previous ListParcels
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


class ListParcelsResponse(proto.Message):
    r"""The response of ListParcels.

    Attributes:
        parcels (MutableSequence[acme_parcels._gapic.acme.parcels_v1.types.Parcel]):
            The parcels.
        next_page_token (str):
            The token of the next page; empty on the
            last.
    """

    @property
    def raw_page(self):
        return self

    parcels: MutableSequence['Parcel'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Parcel',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
