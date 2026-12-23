# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from google.api_core import gapic_v1
from google.api_core import retry as retries
from google.api_core import retry_async as retries_async
from typing import Any, AsyncIterator, Awaitable, Callable, Sequence, Tuple, Optional, Iterator, Union
try:
    OptionalRetry = Union[retries.Retry, gapic_v1.method._MethodDefault, None]
    OptionalAsyncRetry = Union[retries_async.AsyncRetry, gapic_v1.method._MethodDefault, None]
except AttributeError:  # pragma: NO COVER
    OptionalRetry = Union[retries.Retry, object, None]  # type: ignore
    OptionalAsyncRetry = Union[retries_async.AsyncRetry, object, None]  # type: ignore

from acme_orders._gapic.acme.billing_v1.types import billing


class ListInvoicesPager:
    """A pager for iterating through ``list_invoices`` requests.

    This class thinly wraps an initial
    :class:`acme_orders._gapic.acme.billing_v1.types.ListInvoicesResponse` object, and
    provides an ``__iter__`` method to iterate through its
    ``invoices`` field.

    If there are more pages, the ``__iter__`` method will make additional
    ``ListInvoices`` requests and continue to iterate
    through the ``invoices`` field on the
    corresponding responses.

    All the usual :class:`acme_orders._gapic.acme.billing_v1.types.ListInvoicesResponse`
    attributes are available on the pager. If multiple requests are made, only
    the most recent response is retained, and thus used for attribute lookup.
    """
    def __init__(self,
            method: Callable[..., billing.ListInvoicesResponse],
            request: billing.ListInvoicesRequest,
            response: billing.ListInvoicesResponse,
            *,
            retry: OptionalRetry = gapic_v1.method.DEFAULT,
            timeout: Union[float, object] = gapic_v1.method.DEFAULT,
            metadata: Sequence[Tuple[str, Union[str, bytes]]] = ()):
        """Instantiate the pager.

        Args:
            method (Callable): The method that was originally called, and
                which instantiated this pager.
            request (acme_orders._gapic.acme.billing_v1.types.ListInvoicesRequest):
                The initial request object.
            response (acme_orders._gapic.acme.billing_v1.types.ListInvoicesResponse):
                The initial response object.
            retry (google.api_core.retry.Retry): Designation of what errors,
                if any, should be retried.
            timeout (float): The timeout for this request.
            metadata (Sequence[Tuple[str, Union[str, bytes]]]): Key/value pairs which should be
                sent along with the request as metadata. Normally, each value must be of type `str`,
                but for metadata keys ending with the suffix `-bin`, the corresponding values must
                be of type `bytes`.
        """
        self._method = method
        self._request = billing.ListInvoicesRequest(request)
        self._response = response
        self._retry = retry
        self._timeout = timeout
        self._metadata = metadata

    def __getattr__(self, name: str) -> Any:
        return getattr(self._response, name)

    @property
    def pages(self) -> Iterator[billing.ListInvoicesResponse]:
        yield self._response
        while self._response.next_page_token:
            self._request.page_token = self._response.next_page_token
            self._response = self._method(self._request, retry=self._retry, timeout=self._timeout, metadata=self._metadata)
            yield self._response

    def __iter__(self) -> Iterator[billing.Invoice]:
        for page in self.pages:
            yield from page.invoices

    def __repr__(self) -> str:
        return '{0}<{1!r}>'.format(self.__class__.__name__, self._response)


class ListInvoicesAsyncPager:
    """A pager for iterating through ``list_invoices`` requests.

    This class thinly wraps an initial
    :class:`acme_orders._gapic.acme.billing_v1.types.ListInvoicesResponse` object, and
    provides an ``__aiter__`` method to iterate through its
    ``invoices`` field.

    If there are more pages, the ``__aiter__`` method will make additional
    ``ListInvoices`` requests and continue to iterate
    through the ``invoices`` field on the
    corresponding responses.

    All the usual :class:`acme_orders._gapic.acme.billing_v1.types.ListInvoicesResponse`
    attributes are available on the pager. If multiple requests are made, only
    the most recent response is retained, and thus used for attribute lookup.
    """
    def __init__(self,
            method: Callable[..., Awaitable[billing.ListInvoicesResponse]],
            request: billing.ListInvoicesRequest,
            response: billing.ListInvoicesResponse,
            *,
            retry: OptionalAsyncRetry = gapic_v1.method.DEFAULT,
            timeout: Union[float, object] = gapic_v1.method.DEFAULT,
            metadata: Sequence[Tuple[str, Union[str, bytes]]] = ()):
        """Instantiates the pager.

        Args:
            method (Callable): The method that was originally called, and
                which instantiated this pager.
            request (acme_orders._gapic.acme.billing_v1.types.ListInvoicesRequest):
                The initial request object.
            response (acme_orders._gapic.acme.billing_v1.types.ListInvoicesResponse):
                The initial response object.
            retry (google.api_core.retry.AsyncRetry): Designation of what errors,
                if any, should be retried.
            timeout (float): The timeout for this request.
            metadata (Sequence[Tuple[str, Union[str, bytes]]]): Key/value pairs which should be
                sent along with the request as metadata. Normally, each value must be of type `str`,
                but for metadata keys ending with the suffix `-bin`, the corresponding values must
                be of type `bytes`.
        """
        self._method = method
        self._request = billing.ListInvoicesRequest(request)
        self._response = response
        self._retry = retry
        self._timeout = timeout
        self._metadata = metadata

    def __getattr__(self, name: str) -> Any:
        return getattr(self._response, name)

    @property
    async def pages(self) -> AsyncIterator[billing.ListInvoicesResponse]:
        yield self._response
        while self._response.next_page_token:
            self._request.page_token = self._response.next_page_token
            self._response = await self._method(self._request, retry=self._retry, timeout=self._timeout, metadata=self._metadata)
            yield self._response
    def __aiter__(self) -> AsyncIterator[billing.Invoice]:
        async def async_generator():
            async for page in self.pages:
                for response in page.invoices:
                    yield response

        return async_generator()

    def __repr__(self) -> str:
        return '{0}<{1!r}>'.format(self.__class__.__name__, self._response)
