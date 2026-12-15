[**VkDevicePipelineBinaryInternalCacheControlKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevicePipelineBinaryInternalCacheControlKHR.html) — Structure specifying parameter to disable the internal pipeline cache

To disable the implementation’s internal pipeline cache, add a [VkDevicePipelineBinaryInternalCacheControlKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevicePipelineBinaryInternalCacheControlKHR.html) structure to the `pNext` chain of the [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) structure.

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkDevicePipelineBinaryInternalCacheControlKHR {
    VkStructureType sType;
    const void* pNext;
    VkBool32 disableInternalCache;
} VkDevicePipelineBinaryInternalCacheControlKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `disableInternalCache` specifies whether or not to disable the implementation’s internal pipeline cache.

## Description

If the `VkDeviceCreateInfo`::`pNext` chain does not include this structure, then `disableInternalCache` defaults to [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

### Valid Usage

- If [VkPhysicalDevicePipelineBinaryPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineBinaryPropertiesKHR.html)::`pipelineBinaryInternalCacheControl` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), `disableInternalCache` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
