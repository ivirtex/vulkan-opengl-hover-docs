[**vkGetRenderingAreaGranularity**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRenderingAreaGranularity.html) — Returns the granularity for dynamic rendering optimal render area

To query the render area granularity for a render pass instance, call:

```c
// Provided by VK_VERSION_1_4
void vkGetRenderingAreaGranularity(
    VkDevice device,
    const VkRenderingAreaInfo* pRenderingAreaInfo,
    VkExtent2D* pGranularity);
```

```c
// Provided by VK_KHR_maintenance5
// Equivalent to vkGetRenderingAreaGranularity
void vkGetRenderingAreaGranularityKHR(
    VkDevice device,
    const VkRenderingAreaInfo* pRenderingAreaInfo,
    VkExtent2D* pGranularity);
```

## Parameters

- `device` is the logical device that owns the render pass instance.
- `pRenderingAreaInfo` is a pointer to a [VkRenderingAreaInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAreaInfo.html) structure specifying details of the render pass instance to query the render area granularity for.
- `pGranularity` is a pointer to a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) structure in which the granularity is returned.

## Description

The conditions leading to an optimal `renderArea` are:

- the `offset.x` member in `renderArea` is a multiple of the `width` member of the returned [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) (the horizontal granularity).
- the `offset.y` member in `renderArea` is a multiple of the `height` member of the returned [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) (the vertical granularity).
- either the `extent.width` member in `renderArea` is a multiple of the horizontal granularity or `offset.x`+`extent.width` is equal to the `width` of each attachment used in the render pass instance.
- either the `extent.height` member in `renderArea` is a multiple of the vertical granularity or `offset.y`+`extent.height` is equal to the `height` of each attachment used in the render pass instance.

## See Also

[VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkRenderingAreaInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAreaInfo.html)
