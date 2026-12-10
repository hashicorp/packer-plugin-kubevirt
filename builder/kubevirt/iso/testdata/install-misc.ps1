# Copyright IBM Corp. 2013, 2026
# SPDX-License-Identifier: MPL-2.0

Start-Process msiexec -Wait -ArgumentList "/i E:\virtio-win-gt-x64.msi /qn /passive /norestart"
Start-Process msiexec -Wait -ArgumentList "/i E:\guest-agent\qemu-ga-x86_64.msi /qn /passive /norestart"
mv C:\Windows\Panther\unattend.xml C:\Windows\Panther\unattend.install.xml
