[**VkCommandBufferSubmitInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferSubmitInfo.html) — Structure specifying a command buffer submission

The `VkCommandBufferSubmitInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkCommandBufferSubmitInfo {
    VkStructureType sType;
    const void* pNext;
    VkCommandBuffer commandBuffer;
    uint32_t deviceMask;
} VkCommandBufferSubmitInfo;
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to VkCommandBufferSubmitInfo
typedef VkCommandBufferSubmitInfo VkCommandBufferSubmitInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `commandBuffer` is a [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html) to be submitted for execution.
- `deviceMask` is a bitmask indicating which devices in a device group execute the command buffer. A `deviceMask` of `0` is equivalent to setting all bits corresponding to valid devices in the group to `1`.

### Valid Usage

- `commandBuffer` **must** not have been allocated with [VK\_COMMAND\_BUFFER\_LEVEL\_SECONDARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferLevel.html)
- If `deviceMask` is not `0`, it **must** be a valid device mask
- If any render pass instance in `commandBuffer` was recorded with a [VkRenderPassStripeBeginInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeBeginInfoARM.html) structure in its `pNext` chain and did not specify the [VK\_RENDERING\_RESUMING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) flag, a [VkRenderPassStripeSubmitInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeSubmitInfoARM.html) **must** be included in the `pNext` chain
- If a [VkRenderPassStripeSubmitInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeSubmitInfoARM.html) is included in the `pNext` chain, the value of [VkRenderPassStripeSubmitInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeSubmitInfoARM.html)::`stripeSemaphoreInfoCount` **must** be equal to the sum of the [VkRenderPassStripeBeginInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassStripeBeginInfoARM.html)::`stripeInfoCount` parameters provided to render pass instances recorded in `commandBuffer` that did not specify the [VK\_RENDERING\_RESUMING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) flag

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html)
