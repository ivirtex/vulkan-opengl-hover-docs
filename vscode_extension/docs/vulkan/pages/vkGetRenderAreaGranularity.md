[**vkGetRenderAreaGranularity**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRenderAreaGranularity.html) — Returns the granularity for optimal render area

To query the render area granularity, call:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_0
void vkGetRenderAreaGranularity(
    VkDevice                                    device,
    VkRenderPass                                renderPass,
    VkExtent2D*                                 pGranularity);
```

## Parameters

- `device` is the logical device that owns the render pass.
- `renderPass` is a handle to a render pass.
- `pGranularity` is a pointer to a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) structure in which the granularity is returned.

## Description

The conditions leading to an optimal `renderArea` are:

- the `offset.x` member in `renderArea` is a multiple of the `width` member of the returned [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) (the horizontal granularity).
- the `offset.y` member in `renderArea` is a multiple of the `height` member of the returned [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) (the vertical granularity).
- either the `extent.width` member in `renderArea` is a multiple of the horizontal granularity or `offset.x`+`extent.width` is equal to the `width` of the `framebuffer` in the [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html).
- either the `extent.height` member in `renderArea` is a multiple of the vertical granularity or `offset.y`+`extent.height` is equal to the `height` of the `framebuffer` in the [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html).

Subpass dependencies are not affected by the render area, and apply to the entire image subresources attached to the framebuffer as specified in the description of [automatic layout transitions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-layout-transitions). Similarly, pipeline barriers are valid even if their effect extends outside the render area.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html)
