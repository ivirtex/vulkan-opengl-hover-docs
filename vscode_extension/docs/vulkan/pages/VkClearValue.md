[**VkClearValue**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html) — Structure specifying a clear value

The `VkClearValue` union is defined as:

```c
// Provided by VK_VERSION_1_0
typedef union VkClearValue {
    VkClearColorValue color;
    VkClearDepthStencilValue depthStencil;
} VkClearValue;
```

## Members

- `color` specifies the color image clear values to use when clearing a color image or attachment.
- `depthStencil` specifies the depth and stencil clear values to use when clearing a depth/stencil image or attachment.

## Description

This union is used where part of the API requires either color or depth/stencil clear values, depending on the attachment, and defines the initial clear values in the [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) structure.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkClearAttachment](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearAttachment.html), [VkClearColorValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearColorValue.html), [VkClearDepthStencilValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearDepthStencilValue.html), [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html), [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html)
