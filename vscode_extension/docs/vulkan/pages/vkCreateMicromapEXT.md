[**vkCreateMicromapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMicromapEXT.html) — Create a new micromap object

To create a micromap, call:

```c
// Provided by VK_EXT_opacity_micromap
VkResult vkCreateMicromapEXT(
    VkDevice device,
    const VkMicromapCreateInfoEXT* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkMicromapEXT* pMicromap);
```

## Parameters

- `device` is the logical device that creates the micromap structure object.
- `pCreateInfo` is a pointer to a [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html) structure containing parameters affecting creation of the micromap.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pMicromap` is a pointer to a [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) handle in which the resulting micromap object is returned.

## Description

Similar to other objects in Vulkan, the micromap creation merely creates an object with a specific “shape”. The type and quantity of geometry that can be built into a micromap is determined by the parameters of [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html).

The micromap data is stored in the object referred to by `VkMicromapCreateInfoEXT`::`buffer`. Once memory has been bound to that buffer, it must be populated by micromap build or micromap copy commands such as [vkCmdBuildMicromapsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildMicromapsEXT.html), [vkBuildMicromapsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkBuildMicromapsEXT.html), [vkCmdCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapEXT.html), and [vkCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapEXT.html).

> The expected usage for a trace capture/replay tool is that it will serialize and later deserialize the micromap data using micromap copy commands. During capture the tool will set [VkCopyMicromapToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html)::`mode` to [VK\_COPY\_MICROMAP\_MODE\_SERIALIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html), and during replay the tool will set [VkCopyMemoryToMicromapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToMicromapInfoEXT.html)::`mode` to [VK\_COPY\_MICROMAP\_MODE\_DESERIALIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html).

### Valid Usage

- The [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapEXT) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_OPAQUE_CAPTURE_ADDRESS_KHR`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html)
