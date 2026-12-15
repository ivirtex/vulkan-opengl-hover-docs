[**VkRenderPassStripeBeginInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeBeginInfoARM.html) — Structure specifying striped rendering information

The `VkRenderPassStripeBeginInfoARM` structure is defined as:

```c
// Provided by VK_ARM_render_pass_striped
typedef struct VkRenderPassStripeBeginInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t stripeInfoCount;
    const VkRenderPassStripeInfoARM* pStripeInfos;
} VkRenderPassStripeBeginInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stripeInfoCount` is the number of stripes in this render pass instance.
- `pStripeInfos` is a pointer to an array of `stripeInfoCount` [VkRenderPassStripeInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeInfoARM.html) structures describing the stripes used by the render pass instance.

## Description

This structure can be included in the `pNext` chain of [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) or [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) to define how the render pass instance is split into stripes.

### Valid Usage

- `stripeInfoCount` **must** be less than or equal to `VkPhysicalDeviceRenderPassStripedPropertiesARM`::`maxRenderPassStripes`
- The `stripeArea` defined by each element of `pStripeInfos` **must** not overlap the `stripeArea` of any other element

## See Also

[VK\_ARM\_render\_pass\_striped](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_render_pass_striped.html), [VkRenderPassStripeInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeInfoARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
