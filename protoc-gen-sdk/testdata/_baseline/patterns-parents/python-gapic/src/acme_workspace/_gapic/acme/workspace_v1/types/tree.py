# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from __future__ import annotations

from typing import MutableMapping, MutableSequence

import proto  # type: ignore


__protobuf__ = proto.module(
    package='acme.workspace.v1',
    manifest={
        'Project',
        'Dataset',
        'Table',
        'Cluster',
        'GetProjectRequest',
        'GetDatasetRequest',
        'GetTableRequest',
        'GetClusterRequest',
        'ListProjectsRequest',
        'ListProjectsResponse',
        'ListDatasetsRequest',
        'ListDatasetsResponse',
        'ListTablesRequest',
        'ListTablesResponse',
        'ListClustersRequest',
        'ListClustersResponse',
    },
)


class Project(proto.Message):
    r"""A project, the root of the tree.

    Attributes:
        name (str):
            The name of the project.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class Dataset(proto.Message):
    r"""A dataset of a project.

    Attributes:
        name (str):
            The name of the dataset.
        region (str):
            The region the dataset is stored in.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )
    region: str = proto.Field(
        proto.STRING,
        number=2,
    )


class Table(proto.Message):
    r"""A table of a dataset.

    Attributes:
        name (str):
            The name of the table.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class Cluster(proto.Message):
    r"""A cluster of a region.

    Attributes:
        name (str):
            The name of the cluster.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetProjectRequest(proto.Message):
    r"""The request of GetProject.

    Attributes:
        name (str):
            The name of the project.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetDatasetRequest(proto.Message):
    r"""The request of GetDataset.

    Attributes:
        name (str):
            The name of the dataset.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetTableRequest(proto.Message):
    r"""The request of GetTable.

    Attributes:
        name (str):
            The name of the table.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class GetClusterRequest(proto.Message):
    r"""The request of GetCluster.

    Attributes:
        name (str):
            The name of the cluster.
    """

    name: str = proto.Field(
        proto.STRING,
        number=1,
    )


class ListProjectsRequest(proto.Message):
    r"""The request of ListProjects.

    Attributes:
        page_size (int):
            The most projects to return.
        page_token (str):
            A page token from a previous ListProjects.
    """

    page_size: int = proto.Field(
        proto.INT32,
        number=1,
    )
    page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListProjectsResponse(proto.Message):
    r"""The response of ListProjects.

    Attributes:
        projects (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.Project]):
            The projects.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    projects: MutableSequence['Project'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Project',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListDatasetsRequest(proto.Message):
    r"""The request of ListDatasets.

    Attributes:
        parent (str):
            The project.
        page_size (int):
            The most datasets to return.
        page_token (str):
            A page token from a previous ListDatasets.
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


class ListDatasetsResponse(proto.Message):
    r"""The response of ListDatasets.

    Attributes:
        datasets (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.Dataset]):
            The datasets.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    datasets: MutableSequence['Dataset'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Dataset',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListTablesRequest(proto.Message):
    r"""The request of ListTables.

    Attributes:
        parent (str):
            The dataset.
        page_size (int):
            The most tables to return.
        page_token (str):
            A page token from a previous ListTables.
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


class ListTablesResponse(proto.Message):
    r"""The response of ListTables.

    Attributes:
        tables (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.Table]):
            The tables.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    tables: MutableSequence['Table'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Table',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


class ListClustersRequest(proto.Message):
    r"""The request of ListClusters.

    Attributes:
        parent (str):
            The region.
        page_size (int):
            The most clusters to return.
        page_token (str):
            A page token from a previous ListClusters.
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


class ListClustersResponse(proto.Message):
    r"""The response of ListClusters.

    Attributes:
        clusters (MutableSequence[acme_workspace._gapic.acme.workspace_v1.types.Cluster]):
            The clusters.
        next_page_token (str):
            The token of the next page; empty on the last
            one.
    """

    @property
    def raw_page(self):
        return self

    clusters: MutableSequence['Cluster'] = proto.RepeatedField(
        proto.MESSAGE,
        number=1,
        message='Cluster',
    )
    next_page_token: str = proto.Field(
        proto.STRING,
        number=2,
    )


__all__ = tuple(sorted(__protobuf__.manifest))
