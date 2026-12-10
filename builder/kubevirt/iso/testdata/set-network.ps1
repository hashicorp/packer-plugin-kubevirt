# Copyright IBM Corp. 2013, 2026
# SPDX-License-Identifier: MPL-2.0

$profile = Get-NetConnectionProfile
Set-NetConnectionProfile -InterfaceIndex $profile.InterfaceIndex -NetworkCategory Private
