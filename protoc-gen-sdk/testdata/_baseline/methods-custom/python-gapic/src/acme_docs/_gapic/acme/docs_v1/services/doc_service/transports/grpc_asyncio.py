# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
import json
import pickle
import logging as std_logging
import warnings
from typing import Awaitable, Callable, Dict, Optional, Sequence, Tuple, Union
from typing import TYPE_CHECKING

from acme_docs._gapic.acme.docs_v1._compat import _observability, apply_async_channel_interceptors

from google.api_core import client_options as client_options_lib
from google.api_core import gapic_v1
from google.api_core import grpc_helpers_async
from google.api_core import exceptions as core_exceptions
from google.api_core import retry_async as retries
from google.auth import credentials as ga_credentials   # type: ignore
from google.auth.transport.grpc import SslCredentials  # type: ignore
from google.protobuf.json_format import MessageToJson
import google.protobuf.message

import grpc                        # type: ignore
import proto                       # type: ignore
from grpc.experimental import aio  # type: ignore

from acme_docs._gapic.acme.docs_v1.types import docs
from .base import DocServiceTransport, DEFAULT_CLIENT_INFO
from .grpc import DocServiceGrpcTransport


try:
    from google.api_core import client_logging  # type: ignore
    CLIENT_LOGGING_SUPPORTED = True  # pragma: NO COVER
except ImportError:  # pragma: NO COVER
    CLIENT_LOGGING_SUPPORTED = False

_LOGGER = std_logging.getLogger(__name__)


class _LoggingClientAIOInterceptor(grpc.aio.UnaryUnaryClientInterceptor):  # pragma: NO COVER
    async def intercept_unary_unary(self, continuation, client_call_details, request):
        logging_enabled = CLIENT_LOGGING_SUPPORTED and _LOGGER.isEnabledFor(std_logging.DEBUG)
        if logging_enabled:  # pragma: NO COVER
            request_metadata = client_call_details.metadata
            if isinstance(request, proto.Message):
                request_payload = type(request).to_json(request)
            elif isinstance(request, google.protobuf.message.Message):
                request_payload = MessageToJson(request)
            else:
                request_payload = f"{type(request).__name__}: {pickle.dumps(request)!r}"

            request_metadata = {
                key: value.decode("utf-8") if isinstance(value, bytes) else value
                for key, value in request_metadata
            }
            grpc_request = {
                "payload": request_payload,
                "requestMethod": "grpc",
                "metadata": dict(request_metadata),
            }
            _LOGGER.debug(
                f"Sending request for {client_call_details.method}",
                extra = {
                    "serviceName": "acme.docs.v1.DocService",
                    "rpcName": str(client_call_details.method),
                    "request": grpc_request,
                    "metadata": grpc_request["metadata"],
                },
            )
        response = await continuation(client_call_details, request)
        if logging_enabled:  # pragma: NO COVER
            response_metadata = await response.trailing_metadata()
            # Convert gRPC metadata `<class 'grpc.aio._metadata.Metadata'>` to list of tuples
            metadata = dict([(k, str(v)) for k, v in response_metadata]) if response_metadata else None
            result = await response
            if isinstance(result, proto.Message):
                response_payload = type(result).to_json(result)
            elif isinstance(result, google.protobuf.message.Message):
                response_payload = MessageToJson(result)
            else:
                response_payload = f"{type(result).__name__}: {pickle.dumps(result)!r}"
            grpc_response = {
                "payload": response_payload,
                "metadata": metadata,
                "status": "OK",
            }
            _LOGGER.debug(
                f"Received response to rpc {client_call_details.method}.",
                extra = {
                    "serviceName": "acme.docs.v1.DocService",
                    "rpcName": str(client_call_details.method),
                    "response": grpc_response,
                    "metadata": grpc_response["metadata"],
                },
            )
        return response


class DocServiceGrpcAsyncIOTransport(DocServiceTransport):
    """gRPC AsyncIO backend transport for DocService.

    DocService manages documents in folders. Beyond the standard
    Gets it has one custom method of each shape the SDK has to
    place: on a resource, on a collection, on no resource, with an
    additional binding, and with no verb suffix.

    This class defines the same methods as the primary client, so the
    primary client can load the underlying transport implementation
    and call it.

    It sends protocol buffers over the wire using gRPC (which is built on
    top of HTTP/2); the ``grpcio`` package must be installed.
    """

    _grpc_channel: aio.Channel
    _stubs: Dict[str, Callable] = {}

    @classmethod
    def create_channel(cls,
                       host: str = 'docs.acme.example',
                       credentials: Optional[ga_credentials.Credentials] = None,
                       credentials_file: Optional[str] = None,
                       scopes: Optional[Sequence[str]] = None,
                       quota_project_id: Optional[str] = None,
                       **kwargs) -> aio.Channel:
        """Create and return a gRPC AsyncIO channel object.
        Args:
            host (Optional[str]): The host for the channel to use.
            credentials (Optional[~.Credentials]): The
                authorization credentials to attach to requests. These
                credentials identify this application to the service. If
                none are specified, the client will attempt to ascertain
                the credentials from the environment.
            credentials_file (Optional[str]): Deprecated. A file with credentials that can
                be loaded with :func:`google.auth.load_credentials_from_file`. This argument will be
                removed in the next major version of this library.
            scopes (Optional[Sequence[str]]): A optional list of scopes needed for this
                service. These are only used when credentials are not specified and
                are passed to :func:`google.auth.default`.
            quota_project_id (Optional[str]): An optional project to use for billing
                and quota.
            kwargs (Optional[dict]): Keyword arguments, which are passed to the
                channel creation.
        Returns:
            aio.Channel: A gRPC AsyncIO channel object.
        """

        return grpc_helpers_async.create_channel(
            host,
            credentials=credentials,
            credentials_file=credentials_file,
            quota_project_id=quota_project_id,
            default_scopes=cls.AUTH_SCOPES,
            scopes=scopes,
            default_host=cls.DEFAULT_HOST,
            **kwargs
        )

    def __init__(self, *,
            host: str = 'docs.acme.example',
            credentials: Optional[ga_credentials.Credentials] = None,
            credentials_file: Optional[str] = None,
            scopes: Optional[Sequence[str]] = None,
            channel: Optional[Union[aio.Channel, Callable[..., aio.Channel]]] = None,
            api_mtls_endpoint: Optional[str] = None,
            client_cert_source: Optional[Callable[[], Tuple[bytes, bytes]]] = None,
            ssl_channel_credentials: Optional[grpc.ChannelCredentials] = None,
            client_cert_source_for_mtls: Optional[Callable[[], Tuple[bytes, bytes]]] = None,
            quota_project_id: Optional[str] = None,
            client_info: gapic_v1.client_info.ClientInfo = DEFAULT_CLIENT_INFO,
            always_use_jwt_access: Optional[bool] = False,
            api_audience: Optional[str] = None,
            interceptors: Optional[Sequence[Union[aio.ClientInterceptor, Callable[..., aio.ClientInterceptor]]]] = None,
            client_options: Optional[Union[client_options_lib.ClientOptions, dict]] = None,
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
                This argument is ignored if a ``channel`` instance is provided.
            credentials_file (Optional[str]): Deprecated. A file with credentials that can
                be loaded with :func:`google.auth.load_credentials_from_file`.
                This argument is ignored if a ``channel`` instance is provided.
                This argument will be removed in the next major version of this library.
            scopes (Optional[Sequence[str]]): A optional list of scopes needed for this
                service. These are only used when credentials are not specified and
                are passed to :func:`google.auth.default`.
            channel (Optional[Union[aio.Channel, Callable[..., aio.Channel]]]):
                A ``Channel`` instance through which to make calls, or a Callable
                that constructs and returns one. If set to None, ``self.create_channel``
                is used to create the channel. If a Callable is given, it will be called
                with the same arguments as used in ``self.create_channel``.
            api_mtls_endpoint (Optional[str]): Deprecated. The mutual TLS endpoint.
                If provided, it overrides the ``host`` argument and tries to create
                a mutual TLS channel with client SSL credentials from
                ``client_cert_source`` or application default SSL credentials.
            client_cert_source (Optional[Callable[[], Tuple[bytes, bytes]]]):
                Deprecated. A callback to provide client SSL certificate bytes and
                private key bytes, both in PEM format. It is ignored if
                ``api_mtls_endpoint`` is None.
            ssl_channel_credentials (grpc.ChannelCredentials): SSL credentials
                for the grpc channel. It is ignored if a ``channel`` instance is provided.
            client_cert_source_for_mtls (Optional[Callable[[], Tuple[bytes, bytes]]]):
                A callback to provide client certificate bytes and private key bytes,
                both in PEM format. It is used to configure a mutual TLS channel. It is
                ignored if a ``channel`` instance or ``ssl_channel_credentials`` is provided.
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
            interceptors (Optional[Sequence[Union[aio.ClientInterceptor, Callable[..., aio.ClientInterceptor]]]]):
                Additional interceptors (or callables that apply interceptors) to apply to the
                gRPC channel.
            client_options (Optional[Union[google.api_core.client_options.ClientOptions, dict]]):
                Custom options for the client, containing options such as
                custom OpenTelemetry tracer providers.

        Raises:
            google.auth.exceptions.MutualTlsChannelError: If mutual TLS transport
              creation failed for any reason.
          google.api_core.exceptions.DuplicateCredentialArgs: If both ``credentials``
              and ``credentials_file`` are passed.
        """
        self._grpc_channel = None
        self._ssl_channel_credentials = ssl_channel_credentials
        self._stubs: Dict[str, Callable] = {}

        if api_mtls_endpoint:
            warnings.warn("api_mtls_endpoint is deprecated", DeprecationWarning)
        if client_cert_source:
            warnings.warn("client_cert_source is deprecated", DeprecationWarning)

        if isinstance(channel, aio.Channel):
            # Ignore credentials if a channel was passed.
            credentials = None
            self._ignore_credentials = True
            # If a channel was explicitly provided, set it.
            self._grpc_channel = channel
            self._ssl_channel_credentials = None
        else:
            if api_mtls_endpoint:
                host = api_mtls_endpoint

                # Create SSL credentials with client_cert_source or application
                # default SSL credentials.
                if client_cert_source:
                    cert, key = client_cert_source()
                    self._ssl_channel_credentials = grpc.ssl_channel_credentials(
                        certificate_chain=cert, private_key=key
                    )
                else:
                    self._ssl_channel_credentials = SslCredentials().ssl_credentials

            else:
                if client_cert_source_for_mtls and not ssl_channel_credentials:
                    cert, key = client_cert_source_for_mtls()
                    self._ssl_channel_credentials = grpc.ssl_channel_credentials(
                        certificate_chain=cert, private_key=key
                    )

        # The base transport sets the host, credentials and scopes
        super().__init__(
            host=host,
            credentials=credentials,
            credentials_file=credentials_file,
            scopes=scopes,
            quota_project_id=quota_project_id,
            client_info=client_info,
            always_use_jwt_access=always_use_jwt_access,
            api_audience=api_audience,
            client_options=client_options,
        )

        if not self._grpc_channel:
            # initialize with the provided callable or the default channel
            channel_init = channel or type(self).create_channel
            self._grpc_channel = channel_init(
                self._host,
                # use the credentials which are saved
                credentials=self._credentials,
                # Set ``credentials_file`` to ``None`` here as
                # the credentials that we saved earlier should be used.
                credentials_file=None,
                scopes=self._scopes,
                ssl_credentials=self._ssl_channel_credentials,
                quota_project_id=quota_project_id,
                options=[
                    ("grpc.max_send_message_length", -1),
                    ("grpc.max_receive_message_length", -1),
                ],
            )

        channel_interceptors = list(interceptors) if interceptors else []
        self._interceptor = _LoggingClientAIOInterceptor()
        channel_interceptors.append(self._interceptor)

        if (
            _observability is not None
            and (otel_interceptors := _observability.get_otel_async_interceptor(self._client_options)) is not None
        ):
            # NOTE: Coverage tool ignores async interceptors in environments running
            # legacy google-api-core (< 2.36.0) where OpenTelemetry is unavailable.
            # Lifecycle: Can be lifted once lowest constraints require google-api-core >= 2.36.0.
            otel_list = otel_interceptors if isinstance(otel_interceptors, (list, tuple)) else [otel_interceptors]  # pragma: NO COVER
            channel_interceptors.extend(otel_list)  # pragma: NO COVER

        self._grpc_channel = apply_async_channel_interceptors(self._grpc_channel, channel_interceptors)

        self._logged_channel = self._grpc_channel
        # Wrap messages. This must be done after self._logged_channel exists
        self._prep_wrapped_messages(client_info)

    @property
    def grpc_channel(self) -> aio.Channel:
        """Create the channel designed to connect to this service.

        This property caches on the instance; repeated calls return
        the same channel.
        """
        # Return the channel from cache.
        return self._grpc_channel

    @property
    def get_folder(self) -> Callable[
            [docs.GetFolderRequest],
            Awaitable[docs.Folder]]:
        r"""Return a callable for the get folder method over gRPC.

        Gets a folder.

        Returns:
            Callable[[~.GetFolderRequest],
                    Awaitable[~.Folder]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_folder' not in self._stubs:
            self._stubs['get_folder'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/GetFolder',
                request_serializer=docs.GetFolderRequest.serialize,
                response_deserializer=docs.Folder.deserialize,
            )
        return self._stubs['get_folder']

    @property
    def list_folders(self) -> Callable[
            [docs.ListFoldersRequest],
            Awaitable[docs.ListFoldersResponse]]:
        r"""Return a callable for the list folders method over gRPC.

        Lists folders.

        Returns:
            Callable[[~.ListFoldersRequest],
                    Awaitable[~.ListFoldersResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_folders' not in self._stubs:
            self._stubs['list_folders'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/ListFolders',
                request_serializer=docs.ListFoldersRequest.serialize,
                response_deserializer=docs.ListFoldersResponse.deserialize,
            )
        return self._stubs['list_folders']

    @property
    def get_doc(self) -> Callable[
            [docs.GetDocRequest],
            Awaitable[docs.Doc]]:
        r"""Return a callable for the get doc method over gRPC.

        Gets a document.

        Returns:
            Callable[[~.GetDocRequest],
                    Awaitable[~.Doc]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_doc' not in self._stubs:
            self._stubs['get_doc'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/GetDoc',
                request_serializer=docs.GetDocRequest.serialize,
                response_deserializer=docs.Doc.deserialize,
            )
        return self._stubs['get_doc']

    @property
    def list_docs(self) -> Callable[
            [docs.ListDocsRequest],
            Awaitable[docs.ListDocsResponse]]:
        r"""Return a callable for the list docs method over gRPC.

        Lists the documents of a folder.

        Returns:
            Callable[[~.ListDocsRequest],
                    Awaitable[~.ListDocsResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_docs' not in self._stubs:
            self._stubs['list_docs'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/ListDocs',
                request_serializer=docs.ListDocsRequest.serialize,
                response_deserializer=docs.ListDocsResponse.deserialize,
            )
        return self._stubs['list_docs']

    @property
    def archive_doc(self) -> Callable[
            [docs.ArchiveDocRequest],
            Awaitable[docs.Doc]]:
        r"""Return a callable for the archive doc method over gRPC.

        Archives a document. Custom method on a resource: it
        names the document.

        Returns:
            Callable[[~.ArchiveDocRequest],
                    Awaitable[~.Doc]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'archive_doc' not in self._stubs:
            self._stubs['archive_doc'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/ArchiveDoc',
                request_serializer=docs.ArchiveDocRequest.serialize,
                response_deserializer=docs.Doc.deserialize,
            )
        return self._stubs['archive_doc']

    @property
    def import_docs(self) -> Callable[
            [docs.ImportDocsRequest],
            Awaitable[docs.ImportDocsResponse]]:
        r"""Return a callable for the import docs method over gRPC.

        Imports documents into a folder. Custom method on a
        collection: it names the parent folder.

        Returns:
            Callable[[~.ImportDocsRequest],
                    Awaitable[~.ImportDocsResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'import_docs' not in self._stubs:
            self._stubs['import_docs'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/ImportDocs',
                request_serializer=docs.ImportDocsRequest.serialize,
                response_deserializer=docs.ImportDocsResponse.deserialize,
            )
        return self._stubs['import_docs']

    @property
    def normalize_text(self) -> Callable[
            [docs.NormalizeTextRequest],
            Awaitable[docs.NormalizeTextResponse]]:
        r"""Return a callable for the normalize text method over gRPC.

        Normalizes a text. Custom method bound to no
        resource.

        Returns:
            Callable[[~.NormalizeTextRequest],
                    Awaitable[~.NormalizeTextResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'normalize_text' not in self._stubs:
            self._stubs['normalize_text'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/NormalizeText',
                request_serializer=docs.NormalizeTextRequest.serialize,
                response_deserializer=docs.NormalizeTextResponse.deserialize,
            )
        return self._stubs['normalize_text']

    @property
    def export_doc(self) -> Callable[
            [docs.ExportDocRequest],
            Awaitable[docs.ExportDocResponse]]:
        r"""Return a callable for the export doc method over gRPC.

        Exports a document, by GET or, for a long list of
        options, by POST. Custom method with an additional
        binding.

        Returns:
            Callable[[~.ExportDocRequest],
                    Awaitable[~.ExportDocResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'export_doc' not in self._stubs:
            self._stubs['export_doc'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/ExportDoc',
                request_serializer=docs.ExportDocRequest.serialize,
                response_deserializer=docs.ExportDocResponse.deserialize,
            )
        return self._stubs['export_doc']

    @property
    def duplicate_doc(self) -> Callable[
            [docs.DuplicateDocRequest],
            Awaitable[docs.Doc]]:
        r"""Return a callable for the duplicate doc method over gRPC.

        Duplicates a document. Custom method whose path has
        no :verb suffix.

        Returns:
            Callable[[~.DuplicateDocRequest],
                    Awaitable[~.Doc]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'duplicate_doc' not in self._stubs:
            self._stubs['duplicate_doc'] = self._logged_channel.unary_unary(
                '/acme.docs.v1.DocService/DuplicateDoc',
                request_serializer=docs.DuplicateDocRequest.serialize,
                response_deserializer=docs.Doc.deserialize,
            )
        return self._stubs['duplicate_doc']

    def _prep_wrapped_messages(self, client_info):
        """Precompute and cache wrapped methods for async RPC dispatch.

        Overrides the base class method to use asynchronous wrappers and retries.
        """
        self._wrapped_methods = {
            self.get_folder: self._wrap_async_method(
                self.get_folder,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/GetFolder",
            ),
            self.list_folders: self._wrap_async_method(
                self.list_folders,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ListFolders",
            ),
            self.get_doc: self._wrap_async_method(
                self.get_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/GetDoc",
            ),
            self.list_docs: self._wrap_async_method(
                self.list_docs,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ListDocs",
            ),
            self.archive_doc: self._wrap_async_method(
                self.archive_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ArchiveDoc",
            ),
            self.import_docs: self._wrap_async_method(
                self.import_docs,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ImportDocs",
            ),
            self.normalize_text: self._wrap_async_method(
                self.normalize_text,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/NormalizeText",
            ),
            self.export_doc: self._wrap_async_method(
                self.export_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/ExportDoc",
            ),
            self.duplicate_doc: self._wrap_async_method(
                self.duplicate_doc,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.docs.v1.DocService/DuplicateDoc",
            ),
        }

    def close(self):
        return self._logged_channel.close()

    @property
    def kind(self) -> str:
        return "grpc_asyncio"


__all__ = (
    'DocServiceGrpcAsyncIOTransport',
)
