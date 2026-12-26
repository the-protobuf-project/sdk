# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
import json
import pickle
import logging as std_logging
import warnings
from typing import Awaitable, Callable, Dict, Optional, Sequence, Tuple, Union
from typing import TYPE_CHECKING

from acme_catalog._gapic.acme.catalog_v1._compat import _observability, apply_async_channel_interceptors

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

from acme_catalog._gapic.acme.catalog_v1.types import catalog
from .base import CatalogServiceTransport, DEFAULT_CLIENT_INFO
from .grpc import CatalogServiceGrpcTransport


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
                    "serviceName": "acme.catalog.v1.CatalogService",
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
                    "serviceName": "acme.catalog.v1.CatalogService",
                    "rpcName": str(client_call_details.method),
                    "response": grpc_response,
                    "metadata": grpc_response["metadata"],
                },
            )
        return response


class CatalogServiceGrpcAsyncIOTransport(CatalogServiceTransport):
    """gRPC AsyncIO backend transport for CatalogService.

    CatalogService has one List method per way a list can be paged.
    Product is paged by the AIP-158 names and is the control; the others
    are not: ListOrders takes max_results for the page size,
    ListInvoices a uint32 page size, ListRates returns a map as its
    items, and ListEvents returns two repeated fields.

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
                       host: str = 'catalog.acme.example',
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
            host: str = 'catalog.acme.example',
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
                 The hostname to connect to (default: 'catalog.acme.example').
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
    def get_product(self) -> Callable[
            [catalog.GetProductRequest],
            Awaitable[catalog.Product]]:
        r"""Return a callable for the get product method over gRPC.

        Gets a product.

        Returns:
            Callable[[~.GetProductRequest],
                    Awaitable[~.Product]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_product' not in self._stubs:
            self._stubs['get_product'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/GetProduct',
                request_serializer=catalog.GetProductRequest.serialize,
                response_deserializer=catalog.Product.deserialize,
            )
        return self._stubs['get_product']

    @property
    def list_products(self) -> Callable[
            [catalog.ListProductsRequest],
            Awaitable[catalog.ListProductsResponse]]:
        r"""Return a callable for the list products method over gRPC.

        Lists products.

        Returns:
            Callable[[~.ListProductsRequest],
                    Awaitable[~.ListProductsResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_products' not in self._stubs:
            self._stubs['list_products'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/ListProducts',
                request_serializer=catalog.ListProductsRequest.serialize,
                response_deserializer=catalog.ListProductsResponse.deserialize,
            )
        return self._stubs['list_products']

    @property
    def get_order(self) -> Callable[
            [catalog.GetOrderRequest],
            Awaitable[catalog.Order]]:
        r"""Return a callable for the get order method over gRPC.

        Gets a order.

        Returns:
            Callable[[~.GetOrderRequest],
                    Awaitable[~.Order]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_order' not in self._stubs:
            self._stubs['get_order'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/GetOrder',
                request_serializer=catalog.GetOrderRequest.serialize,
                response_deserializer=catalog.Order.deserialize,
            )
        return self._stubs['get_order']

    @property
    def list_orders(self) -> Callable[
            [catalog.ListOrdersRequest],
            Awaitable[catalog.ListOrdersResponse]]:
        r"""Return a callable for the list orders method over gRPC.

        Lists orders.

        Returns:
            Callable[[~.ListOrdersRequest],
                    Awaitable[~.ListOrdersResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_orders' not in self._stubs:
            self._stubs['list_orders'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/ListOrders',
                request_serializer=catalog.ListOrdersRequest.serialize,
                response_deserializer=catalog.ListOrdersResponse.deserialize,
            )
        return self._stubs['list_orders']

    @property
    def get_invoice(self) -> Callable[
            [catalog.GetInvoiceRequest],
            Awaitable[catalog.Invoice]]:
        r"""Return a callable for the get invoice method over gRPC.

        Gets a invoice.

        Returns:
            Callable[[~.GetInvoiceRequest],
                    Awaitable[~.Invoice]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_invoice' not in self._stubs:
            self._stubs['get_invoice'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/GetInvoice',
                request_serializer=catalog.GetInvoiceRequest.serialize,
                response_deserializer=catalog.Invoice.deserialize,
            )
        return self._stubs['get_invoice']

    @property
    def list_invoices(self) -> Callable[
            [catalog.ListInvoicesRequest],
            Awaitable[catalog.ListInvoicesResponse]]:
        r"""Return a callable for the list invoices method over gRPC.

        Lists invoices.

        Returns:
            Callable[[~.ListInvoicesRequest],
                    Awaitable[~.ListInvoicesResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_invoices' not in self._stubs:
            self._stubs['list_invoices'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/ListInvoices',
                request_serializer=catalog.ListInvoicesRequest.serialize,
                response_deserializer=catalog.ListInvoicesResponse.deserialize,
            )
        return self._stubs['list_invoices']

    @property
    def get_rate(self) -> Callable[
            [catalog.GetRateRequest],
            Awaitable[catalog.Rate]]:
        r"""Return a callable for the get rate method over gRPC.

        Gets a rate.

        Returns:
            Callable[[~.GetRateRequest],
                    Awaitable[~.Rate]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_rate' not in self._stubs:
            self._stubs['get_rate'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/GetRate',
                request_serializer=catalog.GetRateRequest.serialize,
                response_deserializer=catalog.Rate.deserialize,
            )
        return self._stubs['get_rate']

    @property
    def list_rates(self) -> Callable[
            [catalog.ListRatesRequest],
            Awaitable[catalog.ListRatesResponse]]:
        r"""Return a callable for the list rates method over gRPC.

        Lists rates.

        Returns:
            Callable[[~.ListRatesRequest],
                    Awaitable[~.ListRatesResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_rates' not in self._stubs:
            self._stubs['list_rates'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/ListRates',
                request_serializer=catalog.ListRatesRequest.serialize,
                response_deserializer=catalog.ListRatesResponse.deserialize,
            )
        return self._stubs['list_rates']

    @property
    def get_event(self) -> Callable[
            [catalog.GetEventRequest],
            Awaitable[catalog.Event]]:
        r"""Return a callable for the get event method over gRPC.

        Gets a event.

        Returns:
            Callable[[~.GetEventRequest],
                    Awaitable[~.Event]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'get_event' not in self._stubs:
            self._stubs['get_event'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/GetEvent',
                request_serializer=catalog.GetEventRequest.serialize,
                response_deserializer=catalog.Event.deserialize,
            )
        return self._stubs['get_event']

    @property
    def list_events(self) -> Callable[
            [catalog.ListEventsRequest],
            Awaitable[catalog.ListEventsResponse]]:
        r"""Return a callable for the list events method over gRPC.

        Lists events.

        Returns:
            Callable[[~.ListEventsRequest],
                    Awaitable[~.ListEventsResponse]]:
                A function that, when called, will call the underlying RPC
                on the server.
        """
        # Generate a "stub function" on-the-fly which will actually make
        # the request.
        # gRPC handles serialization and deserialization, so we just need
        # to pass in the functions for each.
        if 'list_events' not in self._stubs:
            self._stubs['list_events'] = self._logged_channel.unary_unary(
                '/acme.catalog.v1.CatalogService/ListEvents',
                request_serializer=catalog.ListEventsRequest.serialize,
                response_deserializer=catalog.ListEventsResponse.deserialize,
            )
        return self._stubs['list_events']

    def _prep_wrapped_messages(self, client_info):
        """Precompute and cache wrapped methods for async RPC dispatch.

        Overrides the base class method to use asynchronous wrappers and retries.
        """
        self._wrapped_methods = {
            self.get_product: self._wrap_async_method(
                self.get_product,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/GetProduct",
            ),
            self.list_products: self._wrap_async_method(
                self.list_products,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/ListProducts",
            ),
            self.get_order: self._wrap_async_method(
                self.get_order,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/GetOrder",
            ),
            self.list_orders: self._wrap_async_method(
                self.list_orders,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/ListOrders",
            ),
            self.get_invoice: self._wrap_async_method(
                self.get_invoice,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/GetInvoice",
            ),
            self.list_invoices: self._wrap_async_method(
                self.list_invoices,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/ListInvoices",
            ),
            self.get_rate: self._wrap_async_method(
                self.get_rate,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/GetRate",
            ),
            self.list_rates: self._wrap_async_method(
                self.list_rates,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/ListRates",
            ),
            self.get_event: self._wrap_async_method(
                self.get_event,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/GetEvent",
            ),
            self.list_events: self._wrap_async_method(
                self.list_events,
                default_timeout=None,
                client_info=client_info,
                method_name="acme.catalog.v1.CatalogService/ListEvents",
            ),
        }

    def close(self):
        return self._logged_channel.close()

    @property
    def kind(self) -> str:
        return "grpc_asyncio"


__all__ = (
    'CatalogServiceGrpcAsyncIOTransport',
)
