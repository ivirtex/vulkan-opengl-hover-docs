[**VkRenderPassStripeSubmitInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeSubmitInfoARM.html) — Structure specifying striped rendering submit information

The `VkRenderPassStripeSubmitInfoARM` structure is defined as:

```c
// Provided by VK_ARM_render_pass_striped
typedef struct VkRenderPassStripeSubmitInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t stripeSemaphoreInfoCount;
    const VkSemaphoreSubmitInfo* pStripeSemaphoreInfos;
} VkRenderPassStripeSubmitInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stripeSemaphoreInfoCount` is the number of semaphores used to signal stripe completion in the render pass instances in the submitted command buffer.
- `pStripeSemaphoreInfos` is a pointer to an array of `stripeSemaphoreInfoCount` [VkSemaphoreSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html) structures describing the semaphores used to signal stripe completion.

## Description

This structure can be included in the `pNext` chain of [VkCommandBufferSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferSubmitInfo.html) to provide a set of semaphores to be signaled for each striped render pass instance.

The elements of `pStripeSemaphoreInfos` are mapped to render pass instances in [VkCommandBufferSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferSubmitInfo.html)::`commandBuffer` in submission order and in stripe order within each render pass instance. Each semaphore in `pStripeSemaphoreInfos` is signaled when the implementation has completed execution of the associated stripe. In a render pass instance that has multiview enabled, the stripe includes all views in the view mask. In a render pass instance with `layerCount` greater than 1, the stripe includes all layers.

Render pass instances that specify the [VK\_RENDERING\_RESUMING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) will not have any elements of `pStripeSemaphoreInfos` mapped to them. Instead, for suspending and resuming render pass instances, this mapping is done for the first suspending render pass instance, and the per-stripe semaphores are only signaled for the last resuming render pass instance.

### Valid Usage

- The `semaphore` member of each element of `pStripeSemaphoreInfos` **must** have been created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_BINARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

## See Also

[VK\_ARM\_render\_pass\_striped](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_render_pass_striped.html), [VkSemaphoreSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
