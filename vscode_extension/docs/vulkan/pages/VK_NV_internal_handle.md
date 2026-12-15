[**VK_NV_internal_handle**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_internal_handle.html) — device extension

## Description

This extension provides a mechanism for applications to obtain opaque internal driver handles for certain Vulkan objects. These handles are not consumed by any Vulkan command. Applications **must** not dereference them, and **must** only pass them to external APIs that accept them.

The extension defines [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) and adds four commands for obtaining internal handles from different dispatchable object types:

- [vkGetPhysicalDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceInternalHandleNV.html) for `VkPhysicalDevice`
- [vkGetDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceInternalHandleNV.html) for `VkDevice`
- [vkGetQueueInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueInternalHandleNV.html) for `VkQueue`
- [vkGetCommandBufferInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCommandBufferInternalHandleNV.html) for `VkCommandBuffer`

See the [NV Internal Handles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#nv-internal-handles) chapter for details of handle lifetime, synchronization requirements, and command buffer query states.

## New Base Types

- [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html)

## New Commands

- [vkGetCommandBufferInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCommandBufferInternalHandleNV.html)
- [vkGetDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceInternalHandleNV.html)
- [vkGetPhysicalDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceInternalHandleNV.html)
- [vkGetQueueInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueInternalHandleNV.html)

## New Enum Constants

- `VK_NV_INTERNAL_HANDLE_EXTENSION_NAME`
- `VK_NV_INTERNAL_HANDLE_SPEC_VERSION`
