[**VK_NV_external_memory_capabilities**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory_capabilities.html) — instance extension

## Description

Applications may wish to import memory from the Direct 3D API, or export memory to other Vulkan instances. This extension provides a set of capability queries that allow applications determine what types of win32 memory handles an implementation supports for a given set of use cases.

## New Commands

- [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)

## New Structures

- [VkExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatPropertiesNV.html)

## New Enums

- [VkExternalMemoryFeatureFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsNV.html)
- [VkExternalMemoryHandleTypeFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html)

## New Bitmasks

- [VkExternalMemoryFeatureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagsNV.html)
- [VkExternalMemoryHandleTypeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagsNV.html)

## New Enum Constants

- `VK_NV_EXTERNAL_MEMORY_CAPABILITIES_EXTENSION_NAME`
- `VK_NV_EXTERNAL_MEMORY_CAPABILITIES_SPEC_VERSION`
