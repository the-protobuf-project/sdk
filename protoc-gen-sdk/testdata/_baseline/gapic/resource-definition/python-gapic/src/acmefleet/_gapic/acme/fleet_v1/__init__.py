# Copyright 2026 Acme
# SPDX-License-Identifier: MIT
from acmefleet._gapic.acme.fleet_v1 import gapic_version as package_version

import google.api_core as api_core

__version__ = package_version.__version__

# PEP 0810: Explicit Lazy Imports
# Python 3.15+ natively intercepts and defers these imports.
# Developers can disable this behavior and force eager imports.
# For more information, see:
# https://docs.python.org/3.15/library/sys.html#sys.set_lazy_imports_filter
# Older Python versions safely ignore this variable.
__lazy_modules__ = {
"acmefleet._gapic.acme.fleet_v1.services.robot_service",
"acmefleet._gapic.acme.fleet_v1.types.fleet",
}


from .services.robot_service import RobotServiceClient
from .services.robot_service import RobotServiceAsyncClient

from .types.fleet import GetRobotRequest
from .types.fleet import Robot

__all__ = (
    'RobotServiceAsyncClient',
'GetRobotRequest',
'Robot',
'RobotServiceClient',
)

api_core.check_python_version("acmefleet._gapic.acme.fleet_v1")
api_core.check_dependency_versions("acmefleet._gapic.acme.fleet_v1")
