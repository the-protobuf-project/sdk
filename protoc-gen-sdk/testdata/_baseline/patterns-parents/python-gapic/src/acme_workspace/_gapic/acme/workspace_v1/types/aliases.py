# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.workspace.v1',
    manifest={
        'DatasetAlias',
        'GetDatasetAliasRequest',
        'ListDatasetAliasesRequest',
        'ListDatasetAliasesResponse',
    },
)


class DatasetAlias(proto.Message):
    r"""An alias of a dataset, under the same pattern shape as the
    dataset itself.

    Attributes:
        name (str):
            The name of the alias.
        target (str):
            The dataset the alias points at.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    target: str = proto.Field(
        proto.STRING,
        number=2,
    )


class GetDatasetAliasRequest(proto.Message):
    r"""The request of GetDatasetAlias.

    Attributes:
        name (str):
            The name of the alias.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListDatasetAliasesRequest(proto.Message):
    r"""The request of ListDatasetAliases.

    Attributes:
        parent (str):
            The project.
        page_size (int):
            The most aliases to return.
        page_token (str):
            A page token from a previous
            ListDatasetAliases.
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


class ListDatasetAliasesResponse(proto.Message):
    r"""The response of ListDatasetAliases.

    Attributes:
        dataset_aliases (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.DatasetAlias]):
            The aliases.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    dataset_aliases: MutableSequence['DatasetAlias'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='DatasetAlias',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
