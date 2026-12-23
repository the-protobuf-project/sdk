# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.nest.v1',
    manifest={
        'Report',
        'GetReportRequest',
        'ListReportsRequest',
        'ListReportsResponse',
        'PruneReportsRequest',
        'PruneReportsResponse',
    },
)


class Report(proto.Message):
    r"""A report.

    Attributes:
        name (str):
            The name of the report.
        title (str):
            The title of the report.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    title: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetReportRequest(proto.Message):
    r"""The request of GetReport.

    Attributes:
        name (str):
            The name of the report.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListReportsRequest(proto.Message):
    r"""The request of ListReports.

    Attributes:
        page_size (int):
            The most reports to return.
        page_token (str):
            A page token from a previous ListReports.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListReportsResponse(proto.Message):
    r"""The response of ListReports.

    Attributes:
        reports (MutableSequence[acme_nest._gapic.acme.nest_v1.types.Report]):
            The reports.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    reports: MutableSequence['Report'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Report',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class PruneReportsRequest(proto.Message):
    r"""The request of PruneReports.

    Attributes:
        older_than_days (int):
            Prune the reports older than this many days.
    """

    older_than_days: int = proto.Field(
        proto.INT32,
        number=1,
    )


class PruneReportsResponse(proto.Message):
    r"""The response of PruneReports.

    Attributes:
        pruned_count (int):
            How many reports were pruned.
    """

    pruned_count: int = proto.Field(
        proto.INT32,
        number=1,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
