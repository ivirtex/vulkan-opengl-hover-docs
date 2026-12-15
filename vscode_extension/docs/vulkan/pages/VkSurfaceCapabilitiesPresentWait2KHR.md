[**VkSurfaceCapabilitiesPresentWait2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentWait2KHR.html) — Structure describing presentation-wait capabilities of a surface

The `VkSurfaceCapabilitiesPresentWait2KHR` structure is defined as:

```c
// Provided by VK_KHR_present_wait2
typedef struct VkSurfaceCapabilitiesPresentWait2KHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 presentWait2Supported;
} VkSurfaceCapabilitiesPresentWait2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentWait2Supported` is a boolean describing whether the surface is able to support the present-wait extension.

## Description

This structure **can** be included in the `pNext` chain of [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html) to determine support for present-wait. If `presentWait2Supported` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), it indicates that waiting for presentation is not possible for this surface.

Applications **must** not attempt to call [vkWaitForPresent2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForPresent2KHR.html) on a swapchain if `presentWait2Supported` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

## See Also

[VK\_KHR\_present\_wait2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_wait2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
