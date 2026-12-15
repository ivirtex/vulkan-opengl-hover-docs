[**VkRenderPassBeginInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) — Structure specifying render pass begin information

The `VkRenderPassBeginInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkRenderPassBeginInfo {
    VkStructureType        sType;
    const void*            pNext;
    VkRenderPass           renderPass;
    VkFramebuffer          framebuffer;
    VkRect2D               renderArea;
    uint32_t               clearValueCount;
    const VkClearValue*    pClearValues;
} VkRenderPassBeginInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `renderPass` is the render pass to begin an instance of.
- `framebuffer` is the framebuffer containing the attachments that are used with the render pass.
- `renderArea` is the render area that is affected by the render pass instance, and is described in more detail below.
- `clearValueCount` is the number of elements in `pClearValues`.
- `pClearValues` is a pointer to an array of `clearValueCount` [VkClearValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html) structures containing clear values for each attachment, if the attachment uses a `loadOp` value of [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) or if the attachment has a depth/stencil format and uses a `stencilLoadOp` value of [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html). The array is indexed by attachment number. Only elements corresponding to cleared attachments are used. Other elements of `pClearValues` are ignored.

## Description

`renderArea` is the render area that is affected by the render pass instance. The effects of attachment load, store, and multisample resolve operations are restricted to the pixels whose x and y coordinates fall within the render area on all attachments. The render area extends to all layers of `framebuffer`. The application **must** ensure (using scissor if necessary) that all rendering is contained within the render area. The render area, after any transform specified by [VkRenderPassTransformBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTransformBeginInfoQCOM.html)::`transform` is applied, **must** be contained within the framebuffer dimensions.

If [render pass transform](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vertexpostproc-renderpass-transform) is enabled, then `renderArea` **must** equal the framebuffer pre-transformed dimensions. After `renderArea` has been transformed by [VkRenderPassTransformBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassTransformBeginInfoQCOM.html)::`transform`, the resulting render area **must** be equal to the framebuffer dimensions.

If multiview is enabled in `renderPass`, and the [`multiviewPerViewRenderAreas`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiviewPerViewRenderAreas) feature is enabled, and there is an instance of [VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM.html) included in the `pNext` chain with `perViewRenderAreaCount` not equal to `0`, then the elements of [VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM.html)::`pPerViewRenderAreas` override `renderArea` and define a render area for each view. In this case, `renderArea` **must** be an area at least as large as the union of all the per-view render areas.

If the [`subpassShading`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-subpassShading) feature is enabled, then `renderArea` **must** equal the framebuffer dimensions.

> There **may** be a performance cost for using a render area smaller than the framebuffer, unless it matches the render area granularity for the render pass.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkClearValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html), [VkFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebuffer.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBeginRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html), [vkCmdBeginRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass2.html), [vkCmdBeginRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass2.html)
