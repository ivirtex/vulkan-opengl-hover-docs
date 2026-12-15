[**VkClearDepthStencilValue**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearDepthStencilValue.html) — Structure specifying a clear depth stencil value

The `VkClearDepthStencilValue` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkClearDepthStencilValue {
    float depth;
    uint32_t stencil;
} VkClearDepthStencilValue;
```

## Members

- `depth` is the clear value for the depth aspect of the depth/stencil attachment. It is a floating-point value which is automatically converted to the attachment’s format.
- `stencil` is the clear value for the stencil aspect of the depth/stencil attachment. It is a 32-bit integer value which is converted to the attachment’s format by taking the appropriate number of LSBs.

### Valid Usage

- Unless the `VK_EXT_depth_range_unrestricted` extension is enabled `depth` **must** be between `0.0` and `1.0`, inclusive

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkClearValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html), [vkCmdClearDepthStencilImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearDepthStencilImage.html)
