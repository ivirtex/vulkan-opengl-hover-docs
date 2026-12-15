[**VK_AMD_buffer_marker**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_buffer_marker.html) — device extension

## Description

This extension adds a new operation to execute pipelined writes of small marker values into a `VkBuffer` object.

The primary purpose of these markers is to facilitate the development of debugging tools for tracking which pipelined command contributed to device loss.

## New Commands

- [vkCmdWriteBufferMarkerAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteBufferMarkerAMD.html)

If [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) or [VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html) is supported:

- [vkCmdWriteBufferMarker2AMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteBufferMarker2AMD.html)

## New Enum Constants

- `VK_AMD_BUFFER_MARKER_EXTENSION_NAME`
- `VK_AMD_BUFFER_MARKER_SPEC_VERSION`

## Examples

None.
