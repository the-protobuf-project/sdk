# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.common.v1',
    manifest={
        'Unit',
        'Weight',
    },
)


class Unit(proto.Enum):
    r"""A Unit of mass.

    Values:
        UNIT_UNSPECIFIED (0):
            Unset: a weight with this unit is not valid.
        UNIT_GRAM (1):
            Grams: a thousandth of a kilogram.
        UNIT_KILOGRAM (2):
            Kilograms: the SI base unit of mass.
        UNIT_POUND (3):
            Pounds, a trailing comment only.
        UNIT_OUNCE (4):
            No description available.
    """
    UNIT_UNSPECIFIED = 0
    UNIT_GRAM = 1
    UNIT_KILOGRAM = 2
    UNIT_POUND = 3
    UNIT_OUNCE = 4


class Weight(proto.Message):
    r"""A Weight is a mass with its unit.

    It is the one type the shop, the warehouse and the carriers agree
    on, so it lives in the common package. The comment has several
    paragraphs, a list and a code span, to see how each SDK renders an
    imported comment:

    - the amount is never negative;
    - the unit is never UNIT_UNSPECIFIED once the weight is set.

    Use ``value`` with ``unit``: 1.5 kg is {value: 1.5, unit:
    UNIT_KILOGRAM}.

    Attributes:
        value (float):
            The amount, in the unit below. Never
            negative.
        unit (acme_parcels._gapic.acme.common_v1.types.Unit):
            The unit of the amount.
        tolerance (acme_parcels._gapic.acme.common_v1.types.Weight.Tolerance):
            How exact the measurement is.
        calibrated (bool):
            Whether the scale was calibrated. Not every
            scale is. // trailing
    """

    class Tolerance(proto.Message):
        r"""The tolerance of a measurement.

        Attributes:
            plus_minus (float):
                How far the true weight may be from the
                measured one, in the weight's unit.
        """

        plus_minus: float = proto.Field(
            proto.DOUBLE,
            number=1,
        )

    value: float = proto.Field(
        proto.DOUBLE,
        number=1,
    )
    unit: 'Unit' = proto.Field(
        proto.ENUM,
        number=2,
        enum='Unit',
    )
    tolerance: Tolerance = proto.Field(
        proto.MESSAGE,
        number=3,
        message=Tolerance,
    )
    calibrated: bool = proto.Field(
        proto.BOOL,
        number=4,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
