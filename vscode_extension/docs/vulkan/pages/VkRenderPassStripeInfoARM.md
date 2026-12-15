[**VkRenderPassStripeInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeInfoARM.html) — Structure specifying per rendering stripe information

The `VkRenderPassStripeInfoARM` structure is defined as:

```c
// Provided by VK_ARM_render_pass_striped
typedef struct VkRenderPassStripeInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkRect2D stripeArea;
} VkRenderPassStripeInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stripeArea` is the stripe area, and is described in more detail below.

## Description

`stripeArea` is the render area that is affected by this stripe of the render pass instance. It **must** be a subregion of the `renderArea` of the render pass instance.

### Valid Usage

- `stripeArea.offset.x` **must** be a multiple of [VkPhysicalDeviceRenderPassStripedPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRenderPassStripedPropertiesARM.html)::`renderPassStripeGranularity.width`
- `stripeArea.extent.width` **must** be a multiple of [VkPhysicalDeviceRenderPassStripedPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRenderPassStripedPropertiesARM.html)::`renderPassStripeGranularity.width`, or the sum of `stripeArea.offset.x` and `stripeArea.extent.width` **must** be equal to the `renderArea.extent.width` of the render pass instance
- `stripeArea.offset.y` **must** be a multiple of [VkPhysicalDeviceRenderPassStripedPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRenderPassStripedPropertiesARM.html)::`renderPassStripeGranularity.height`
- `stripeArea.extent.height` **must** be a multiple of [VkPhysicalDeviceRenderPassStripedPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRenderPassStripedPropertiesARM.html)::`renderPassStripeGranularity.height`, or the sum of `stripeArea.offset.y` and `stripeArea.extent.height` **must** be equal to the `renderArea.extent.height` of the render pass instance

## See Also

[VK\_ARM\_render\_pass\_striped](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_render_pass_striped.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkRenderPassStripeBeginInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeBeginInfoARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
