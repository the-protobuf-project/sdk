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

from acme._gapic.acme.shop_v1.types import shop


class ListShelvesPager:
    """A pager for iterating through ``list_shelves`` requests.

    This class thinly wraps an initial
    :class:`acme._gapic.acme.shop_v1.types.ListShelvesResponse` object, and
    provides an ``__iter__`` method to iterate through its
    ``shelves`` field.

    If there are more pages, the ``__iter__`` method will make additional
    ``ListShelves`` requests and continue to iterate
    through the ``shelves`` field on the
    corresponding responses.

    All the usual :class:`acme._gapic.acme.shop_v1.types.ListShelvesResponse`
    attributes are available on the pager. If multiple requests are made, only
    the most recent response is retained, and thus used for attribute lookup.
    """
    def __init__(self,
            method: Callable[..., shop.ListShelvesResponse],
            request: shop.ListShelvesRequest,
            response: shop.ListShelvesResponse,
            *,
            retry: OptionalRetry = gapic_v1.method.DEFAULT,
            timeout: Union[float, object] = gapic_v1.method.DEFAULT,
            metadata: Sequence[Tuple[str, Union[str, bytes]]] = ()):
        """Instantiate the pager.

        Args:
            method (Callable): The method that was originally called, and
                which instantiated this pager.
            request (acme._gapic.acme.shop_v1.types.ListShelvesRequest):
                The initial request object.
            response (acme._gapic.acme.shop_v1.types.ListShelvesResponse):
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
        self._request = shop.ListShelvesRequest(request)
        self._response = response
        self._retry = retry
        self._timeout = timeout
        self._metadata = metadata

    def __getattr__(self, name: str) -> Any:
        return getattr(self._response, name)

    @property
    def pages(self) -> Iterator[shop.ListShelvesResponse]:
        yield self._response
        while self._response.next_page_token:
            self._request.page_token = self._response.next_page_token
            self._response = self._method(self._request, retry=self._retry, timeout=self._timeout, metadata=self._metadata)
            yield self._response

    def __iter__(self) -> Iterator[shop.Shelf]:
        for page in self.pages:
            yield from page.shelves

    def __repr__(self) -> str:
        return '{0}<{1!r}>'.format(self.__class__.__name__, self._response)


class ListShelvesAsyncPager:
    """A pager for iterating through ``list_shelves`` requests.

    This class thinly wraps an initial
    :class:`acme._gapic.acme.shop_v1.types.ListShelvesResponse` object, and
    provides an ``__aiter__`` method to iterate through its
    ``shelves`` field.

    If there are more pages, the ``__aiter__`` method will make additional
    ``ListShelves`` requests and continue to iterate
    through the ``shelves`` field on the
    corresponding responses.

    All the usual :class:`acme._gapic.acme.shop_v1.types.ListShelvesResponse`
    attributes are available on the pager. If multiple requests are made, only
    the most recent response is retained, and thus used for attribute lookup.
    """
    def __init__(self,
            method: Callable[..., Awaitable[shop.ListShelvesResponse]],
            request: shop.ListShelvesRequest,
            response: shop.ListShelvesResponse,
            *,
            retry: OptionalAsyncRetry = gapic_v1.method.DEFAULT,
            timeout: Union[float, object] = gapic_v1.method.DEFAULT,
            metadata: Sequence[Tuple[str, Union[str, bytes]]] = ()):
        """Instantiates the pager.

        Args:
            method (Callable): The method that was originally called, and
                which instantiated this pager.
            request (acme._gapic.acme.shop_v1.types.ListShelvesRequest):
                The initial request object.
            response (acme._gapic.acme.shop_v1.types.ListShelvesResponse):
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
        self._request = shop.ListShelvesRequest(request)
        self._response = response
        self._retry = retry
        self._timeout = timeout
        self._metadata = metadata

    def __getattr__(self, name: str) -> Any:
        return getattr(self._response, name)

    @property
    async def pages(self) -> AsyncIterator[shop.ListShelvesResponse]:
        yield self._response
        while self._response.next_page_token:
            self._request.page_token = self._response.next_page_token
            self._response = await self._method(self._request, retry=self._retry, timeout=self._timeout, metadata=self._metadata)
            yield self._response
    def __aiter__(self) -> AsyncIterator[shop.Shelf]:
        async def async_generator():
            async for page in self.pages:
                for response in page.shelves:
                    yield response

        return async_generator()

    def __repr__(self) -> str:
        return '{0}<{1!r}>'.format(self.__class__.__name__, self._response)


class ListBooksPager:
    """A pager for iterating through ``list_books`` requests.

    This class thinly wraps an initial
    :class:`acme._gapic.acme.shop_v1.types.ListBooksResponse` object, and
    provides an ``__iter__`` method to iterate through its
    ``books`` field.

    If there are more pages, the ``__iter__`` method will make additional
    ``ListBooks`` requests and continue to iterate
    through the ``books`` field on the
    corresponding responses.

    All the usual :class:`acme._gapic.acme.shop_v1.types.ListBooksResponse`
    attributes are available on the pager. If multiple requests are made, only
    the most recent response is retained, and thus used for attribute lookup.
    """
    def __init__(self,
            method: Callable[..., shop.ListBooksResponse],
            request: shop.ListBooksRequest,
            response: shop.ListBooksResponse,
            *,
            retry: OptionalRetry = gapic_v1.method.DEFAULT,
            timeout: Union[float, object] = gapic_v1.method.DEFAULT,
            metadata: Sequence[Tuple[str, Union[str, bytes]]] = ()):
        """Instantiate the pager.

        Args:
            method (Callable): The method that was originally called, and
                which instantiated this pager.
            request (acme._gapic.acme.shop_v1.types.ListBooksRequest):
                The initial request object.
            response (acme._gapic.acme.shop_v1.types.ListBooksResponse):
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
        self._request = shop.ListBooksRequest(request)
        self._response = response
        self._retry = retry
        self._timeout = timeout
        self._metadata = metadata

    def __getattr__(self, name: str) -> Any:
        return getattr(self._response, name)

    @property
    def pages(self) -> Iterator[shop.ListBooksResponse]:
        yield self._response
        while self._response.next_page_token:
            self._request.page_token = self._response.next_page_token
            self._response = self._method(self._request, retry=self._retry, timeout=self._timeout, metadata=self._metadata)
            yield self._response

    def __iter__(self) -> Iterator[shop.Book]:
        for page in self.pages:
            yield from page.books

    def __repr__(self) -> str:
        return '{0}<{1!r}>'.format(self.__class__.__name__, self._response)


class ListBooksAsyncPager:
    """A pager for iterating through ``list_books`` requests.

    This class thinly wraps an initial
    :class:`acme._gapic.acme.shop_v1.types.ListBooksResponse` object, and
    provides an ``__aiter__`` method to iterate through its
    ``books`` field.

    If there are more pages, the ``__aiter__`` method will make additional
    ``ListBooks`` requests and continue to iterate
    through the ``books`` field on the
    corresponding responses.

    All the usual :class:`acme._gapic.acme.shop_v1.types.ListBooksResponse`
    attributes are available on the pager. If multiple requests are made, only
    the most recent response is retained, and thus used for attribute lookup.
    """
    def __init__(self,
            method: Callable[..., Awaitable[shop.ListBooksResponse]],
            request: shop.ListBooksRequest,
            response: shop.ListBooksResponse,
            *,
            retry: OptionalAsyncRetry = gapic_v1.method.DEFAULT,
            timeout: Union[float, object] = gapic_v1.method.DEFAULT,
            metadata: Sequence[Tuple[str, Union[str, bytes]]] = ()):
        """Instantiates the pager.

        Args:
            method (Callable): The method that was originally called, and
                which instantiated this pager.
            request (acme._gapic.acme.shop_v1.types.ListBooksRequest):
                The initial request object.
            response (acme._gapic.acme.shop_v1.types.ListBooksResponse):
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
        self._request = shop.ListBooksRequest(request)
        self._response = response
        self._retry = retry
        self._timeout = timeout
        self._metadata = metadata

    def __getattr__(self, name: str) -> Any:
        return getattr(self._response, name)

    @property
    async def pages(self) -> AsyncIterator[shop.ListBooksResponse]:
        yield self._response
        while self._response.next_page_token:
            self._request.page_token = self._response.next_page_token
            self._response = await self._method(self._request, retry=self._retry, timeout=self._timeout, metadata=self._metadata)
            yield self._response
    def __aiter__(self) -> AsyncIterator[shop.Book]:
        async def async_generator():
            async for page in self.pages:
                for response in page.books:
                    yield response

        return async_generator()

    def __repr__(self) -> str:
        return '{0}<{1!r}>'.format(self.__class__.__name__, self._response)
