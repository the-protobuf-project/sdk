# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
import abc
from typing import Awaitable, Callable, Dict, Optional, Sequence, Union

from acme_docs._gapic.acme.docs_v1 import gapic_version as package_version
from acme_docs._gapic.acme.docs_v1._compat import (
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

from acme_docs._gapic.acme.docs_v1.types import docs

DEFAULT_CLIENT_INFO = gapic_v1.client_info.ClientInfo(gapic_version=package_version.__version__)
DEFAULT_CLIENT_INFO.protobuf_runtime_version = google.protobuf.__version__


class DocServiceTransport(abc.ABC):
    """Abstract transport class for DocService."""

    AUTH_SCOPES = (
    )

    DEFAULT_HOST: str = 'docs.acme.example'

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
                 The hostname to connect to (default: 'docs.acme.example').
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
            self.get_folder: self._wrap_method(
                self.get_folder,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/GetFolder",
            ),
            self.list_folders: self._wrap_method(
                self.list_folders,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ListFolders",
            ),
            self.get_doc: self._wrap_method(
                self.get_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/GetDoc",
            ),
            self.list_docs: self._wrap_method(
                self.list_docs,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ListDocs",
            ),
            self.archive_doc: self._wrap_method(
                self.archive_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ArchiveDoc",
            ),
            self.import_docs: self._wrap_method(
                self.import_docs,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ImportDocs",
            ),
            self.normalize_text: self._wrap_method(
                self.normalize_text,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/NormalizeText",
            ),
            self.export_doc: self._wrap_method(
                self.export_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ExportDoc",
            ),
            self.duplicate_doc: self._wrap_method(
                self.duplicate_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/DuplicateDoc",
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
    def get_folder(self) -> Callable[
            [docs.GetFolderRequest],
            Union[
                docs.Folder,
                Awaitable[docs.Folder]
            ]]:
        raise NotImplementedError()

    @property
    def list_folders(self) -> Callable[
            [docs.ListFoldersRequest],
            Union[
                docs.ListFoldersResponse,
                Awaitable[docs.ListFoldersResponse]
            ]]:
        raise NotImplementedError()

    @property
    def get_doc(self) -> Callable[
            [docs.GetDocRequest],
            Union[
                docs.Doc,
                Awaitable[docs.Doc]
            ]]:
        raise NotImplementedError()

    @property
    def list_docs(self) -> Callable[
            [docs.ListDocsRequest],
            Union[
                docs.ListDocsResponse,
                Awaitable[docs.ListDocsResponse]
            ]]:
        raise NotImplementedError()

    @property
    def archive_doc(self) -> Callable[
            [docs.ArchiveDocRequest],
            Union[
                docs.Doc,
                Awaitable[docs.Doc]
            ]]:
        raise NotImplementedError()

    @property
    def import_docs(self) -> Callable[
            [docs.ImportDocsRequest],
            Union[
                docs.ImportDocsResponse,
                Awaitable[docs.ImportDocsResponse]
            ]]:
        raise NotImplementedError()

    @property
    def normalize_text(self) -> Callable[
            [docs.NormalizeTextRequest],
            Union[
                docs.NormalizeTextResponse,
                Awaitable[docs.NormalizeTextResponse]
            ]]:
        raise NotImplementedError()

    @property
    def export_doc(self) -> Callable[
            [docs.ExportDocRequest],
            Union[
                docs.ExportDocResponse,
                Awaitable[docs.ExportDocResponse]
            ]]:
        raise NotImplementedError()

    @property
    def duplicate_doc(self) -> Callable[
            [docs.DuplicateDocRequest],
            Union[
                docs.Doc,
                Awaitable[docs.Doc]
            ]]:
        raise NotImplementedError()

    @property
    def kind(self) -> str:
        raise NotImplementedError()


__all__ = (
    'DocServiceTransport',
)
