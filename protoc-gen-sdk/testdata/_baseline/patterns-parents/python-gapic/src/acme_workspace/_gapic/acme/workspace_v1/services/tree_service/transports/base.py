# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
import abc
from typing import Awaitable, Callable, Dict, Optional, Sequence, Union

from acme_workspace._gapic.acme.workspace_v1 import gapic_version as package_version
from acme_workspace._gapic.acme.workspace_v1._compat import (
    ASYNC_WRAP_METHOD_SUPPORTS_KIND as _ASYNC_WRAP_METHOD_SUPPORTS_KIND,
    WRAP_METHOD_SUPPORTS_TRACING as _WRAP_METHOD_SUPPORTS_TRACING,
)
_ASYNC_WRAP_METHOD_SUPPORTS_TRACING = _WRAP_METHOD_SUPPORTS_TRACING
_WRAP_METHOD_SUPPORTS_KIND = _WRAP_METHOD_SUPPORTS_TRACING

import google.auth  # type: ignore
import google.api_core
from google.api_core import client_options as client_options_lib
from google.api_core import exceptions as core_exceptions
from google.api_core import gapic_v1
from google.api_core import retry as retries
from google.auth import credentials as ga_credentials  # type: ignore
from google.oauth2 import service_account # type: ignore
import google.protobuf

from acme_workspace._gapic.acme.workspace_v1.types import tree

DEFAULT_CLIENT_INFO = gapic_v1.client_info.ClientInfo(gapic_version=package_version.__version__)
DEFAULT_CLIENT_INFO.protobuf_runtime_version = google.protobuf.__version__


class TreeServiceTransport(abc.ABC):
    """Abstract transport class for TreeService."""

    AUTH_SCOPES = (
    )

    DEFAULT_HOST: str = 'workspace.acme.example'

    def __init__(
            self, *,
            host: str = DEFAULT_HOST,
            credentials: Optional[ga_credentials.Credentials] = None,
            credentials_file: Optional[str] = None,
            scopes: Optional[Sequence[str]] = None,
            quota_project_id: Optional[str] = None,
            client_info: gapic_v1.client_info.ClientInfo = DEFAULT_CLIENT_INFO,
            always_use_jwt_access: Optional[bool] = False,
            api_audience: Optional[str] = None,
            client_options: Optional[Union[client_options_lib.ClientOptions, dict]] = None,
            **kwargs,
            ) -> None:
        """Instantiate the transport.

        Args:
            host (Optional[str]):
                 The hostname to connect to (default: 'workspace.acme.example').
            credentials (Optional[google.auth.credentials.Credentials]): The
                authorization credentials to attach to requests. These
                credentials identify the application to the service; if none
                are specified, the client will attempt to ascertain the
                credentials from the environment.
            credentials_file (Optional[str]): Deprecated. A file with credentials that can
                be loaded with :func:`google.auth.load_credentials_from_file`.
                This argument is mutually exclusive with credentials. This argument will be
                removed in the next major version of this library.
            scopes (Optional[Sequence[str]]): A list of scopes.
            quota_project_id (Optional[str]): An optional project to use for billing
                and quota.
            client_info (google.api_core.gapic_v1.client_info.ClientInfo):
                The client info used to send a user-agent string along with
                API requests. If ``None``, then default info will be used.
                Generally, you only need to set this if you're developing
                your own client library.
            always_use_jwt_access (Optional[bool]): Whether self signed JWT should
                be used for service account credentials.
            api_audience (Optional[str]): The intended audience for the API calls
                to the service that will be set when using certain 3rd party
                authentication flows. Audience is typically a resource identifier.
                If not set, the host value will be used as a default.
            client_options (Optional[Union[google.api_core.client_options.ClientOptions, dict]]):
                Custom options for the client, containing options such as
                custom OpenTelemetry tracer providers.
        """

        # Save the scopes.
        self._scopes = scopes
        if not hasattr(self, "_ignore_credentials"):
            self._ignore_credentials: bool = False

        # If no credentials are provided, then determine the appropriate
        # defaults.
        if credentials and credentials_file:
            raise core_exceptions.DuplicateCredentialArgs("'credentials_file' and 'credentials' are mutually exclusive")

        if credentials_file is not None:
            credentials, _ = google.auth.load_credentials_from_file(
                                credentials_file,
                                scopes=scopes,
                                quota_project_id=quota_project_id,
                                default_scopes=self.AUTH_SCOPES,
                            )
        elif credentials is None and not self._ignore_credentials:
            credentials, _ = google.auth.default(scopes=scopes, quota_project_id=quota_project_id, default_scopes=self.AUTH_SCOPES)
            # Don't apply audience if the credentials file passed from user.
            if hasattr(credentials, "with_gdch_audience"):
                credentials = credentials.with_gdch_audience(api_audience if api_audience else host)

        # If the credentials are service account credentials, then always try to use self signed JWT.
        if always_use_jwt_access and isinstance(credentials, service_account.Credentials) and hasattr(service_account.Credentials, "with_always_use_jwt_access"):
            credentials = credentials.with_always_use_jwt_access(True)

        # Save the credentials.
        self._credentials = credentials

        # Save the hostname. Default to port 443 (HTTPS) if none is specified.
        if ':' not in host:
            host += ':443'
        self._host = host

        self._client_options = client_options
        self._wrapped_methods: Dict[Callable, Callable] = {}

    @property
    def host(self):
        return self._host

    def _wrap_method(self, func, *args, **kwargs):
        """Wrap an RPC method with common client-level features.

        Applies retry, timeout, metadata, and tracing wrappers to the
        underlying RPC method callable. If the runtime `google-api-core`
        version supports tracing, transport attributes (`client_options` and
        `kind`) are injected. Otherwise, tracing-specific arguments are
        stripped for backward compatibility with older `google-api-core`
        versions.
        """
        if _WRAP_METHOD_SUPPORTS_TRACING:
            kwargs["client_options"] = self._client_options
            try:
                kind = self.kind
            except NotImplementedError:
                kind = None
            if kind:
                kwargs["kind"] = kind
            return gapic_v1.method.wrap_method(func, *args, **kwargs)
        # Fallback for older runtime versions of google-api-core:
        # - Era 1 (< 2.29.0): Neither tracing args nor `kind` are supported.
        # - Era 2 (>= 2.29.0, < 2.36.0): `kind` is supported (prevents REST from
        #   falling back to gRPC wrapping), but tracing args are not.
        # (These fallbacks can be removed once google-api-core < 2.36.0 is no longer supported.)
        for k in ["client_options", "method_name", "is_streaming"]:
            kwargs.pop(k, None)

        try:
            kind = self.kind
        except NotImplementedError:
            kind = None

        if _WRAP_METHOD_SUPPORTS_KIND and kind:
            kwargs["kind"] = kind
        else:
            kwargs.pop("kind", None)

        return gapic_v1.method.wrap_method(func, *args, **kwargs)

    def _wrap_async_method(self, func, *args, **kwargs):
        """Wrap an async RPC method with common client-level features.

        Applies asynchronous retry, timeout, metadata, and tracing wrappers
        to the underlying RPC method callable. If the runtime `google-api-core`
        version supports tracing, transport attributes (`client_options` and
        `kind`) are injected. Otherwise, tracing-specific arguments are
        stripped for backward compatibility with older `google-api-core`
        versions.
        """
        if _ASYNC_WRAP_METHOD_SUPPORTS_TRACING:
            kwargs["client_options"] = self._client_options
            try:
                kind = self.kind
            except NotImplementedError:
                kind = None
            if kind:
                kwargs["kind"] = kind
            return gapic_v1.method_async.wrap_method(func, *args, **kwargs)
        # Fallback for older runtime versions of google-api-core:
        # - Era 1 (< 2.29.0): Neither tracing args nor `kind` are supported.
        # - Era 2 (>= 2.29.0, < 2.36.0): `kind` is supported (prevents REST from
        #   falling back to gRPC wrapping), but tracing args are not.
        # (These fallbacks can be removed once google-api-core < 2.36.0 is no longer supported.)
        for k in ["client_options", "method_name", "is_streaming"]:
            kwargs.pop(k, None)

        try:
            kind = self.kind
        except NotImplementedError:
            kind = None

        if _ASYNC_WRAP_METHOD_SUPPORTS_KIND and kind:
            kwargs["kind"] = kind
        else:
            kwargs.pop("kind", None)

        return gapic_v1.method_async.wrap_method(func, *args, **kwargs)

    def _prep_wrapped_messages(self, client_info):
        """Precompute and cache wrapped methods for RPC dispatch."""
        self._wrapped_methods = {
            self.get_project: self._wrap_method(
                self.get_project,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/GetProject",
            ),
            self.list_projects: self._wrap_method(
                self.list_projects,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/ListProjects",
            ),
            self.get_dataset: self._wrap_method(
                self.get_dataset,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/GetDataset",
            ),
            self.list_datasets: self._wrap_method(
                self.list_datasets,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/ListDatasets",
            ),
            self.get_table: self._wrap_method(
                self.get_table,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/GetTable",
            ),
            self.list_tables: self._wrap_method(
                self.list_tables,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/ListTables",
            ),
            self.get_cluster: self._wrap_method(
                self.get_cluster,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/GetCluster",
            ),
            self.list_clusters: self._wrap_method(
                self.list_clusters,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.workspace.v1.TreeService/ListClusters",
            ),
         }

    def close(self):
        """Closes resources associated with the transport.

       .. warning::
            Only call this method if the transport is NOT shared
            with other clients - this may cause errors in other clients!
        """
        raise NotImplementedError()

    @property
    def get_project(self) -> Callable[
            [tree.GetProjectRequest],
            Union[
                tree.Project,
                Awaitable[tree.Project]
            ]]:
        raise NotImplementedError()

    @property
    def list_projects(self) -> Callable[
            [tree.ListProjectsRequest],
            Union[
                tree.ListProjectsResponse,
                Awaitable[tree.ListProjectsResponse]
            ]]:
        raise NotImplementedError()

    @property
    def get_dataset(self) -> Callable[
            [tree.GetDatasetRequest],
            Union[
                tree.Dataset,
                Awaitable[tree.Dataset]
            ]]:
        raise NotImplementedError()

    @property
    def list_datasets(self) -> Callable[
            [tree.ListDatasetsRequest],
            Union[
                tree.ListDatasetsResponse,
                Awaitable[tree.ListDatasetsResponse]
            ]]:
        raise NotImplementedError()

    @property
    def get_table(self) -> Callable[
            [tree.GetTableRequest],
            Union[
                tree.Table,
                Awaitable[tree.Table]
            ]]:
        raise NotImplementedError()

    @property
    def list_tables(self) -> Callable[
            [tree.ListTablesRequest],
            Union[
                tree.ListTablesResponse,
                Awaitable[tree.ListTablesResponse]
            ]]:
        raise NotImplementedError()

    @property
    def get_cluster(self) -> Callable[
            [tree.GetClusterRequest],
            Union[
                tree.Cluster,
                Awaitable[tree.Cluster]
            ]]:
        raise NotImplementedError()

    @property
    def list_clusters(self) -> Callable[
            [tree.ListClustersRequest],
            Union[
                tree.ListClustersResponse,
                Awaitable[tree.ListClustersResponse]
            ]]:
        raise NotImplementedError()

    @property
    def kind(self) -> str:
        raise NotImplementedError()


__all__ = (
    'TreeServiceTransport',
)
