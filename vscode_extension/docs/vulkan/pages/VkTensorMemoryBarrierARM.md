[**VkTensorMemoryBarrierARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryBarrierARM.html) — Structure specifying a tensor memory barrier

The `VkTensorMemoryBarrierARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorMemoryBarrierARM {
    VkStructureType sType;
    const void* pNext;
    VkPipelineStageFlags2 srcStageMask;
    VkAccessFlags2 srcAccessMask;
    VkPipelineStageFlags2 dstStageMask;
    VkAccessFlags2 dstAccessMask;
    uint32_t srcQueueFamilyIndex;
    uint32_t dstQueueFamilyIndex;
    VkTensorARM tensor;
} VkTensorMemoryBarrierARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcStageMask` is a [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html) mask of pipeline stages to be included in the [first synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes).
- `srcAccessMask` is a [VkAccessFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2.html) mask of access flags to be included in the [first access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes).
- `dstStageMask` is a [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html) mask of pipeline stages to be included in the [second synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes).
- `dstAccessMask` is a [VkAccessFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2.html) mask of access flags to be included in the [second access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes).
- `srcQueueFamilyIndex` is the source queue family for a [queue family ownership transfer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers).
- `dstQueueFamilyIndex` is the destination queue family for a [queue family ownership transfer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers).
- `tensor` is a handle to the tensor whose backing memory is affected by the barrier.

## Description

The first [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) and [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) described by this structure include only operations and memory accesses specified by `srcStageMask` and `srcAccessMask`.

The second [synchronization scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-scopes) and [access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) described by this structure include only operations and memory accesses specified by `dstStageMask` and `dstAccessMask`.

Both [access scopes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes) are limited to only memory accesses to `tensor`.

If `tensor` was created with [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), and `srcQueueFamilyIndex` is not equal to `dstQueueFamilyIndex`, this memory barrier defines a [queue family transfer operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers). When executed on a queue in the family identified by `srcQueueFamilyIndex`, this barrier defines a [queue family release operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers-release) for the specified tensor, and the second synchronization and access scopes do not synchronize operations on that queue. When executed on a queue in the family identified by `dstQueueFamilyIndex`, this barrier defines a [queue family acquire operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers-acquire) for the specified tensor, and the first synchronization and access scopes do not synchronize operations on that queue.

A [queue family transfer operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers) is also defined if the values are not equal, and either is one of the special queue family values reserved for external memory ownership transfers, as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers). A [queue family release operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers-release) is defined when `dstQueueFamilyIndex` is one of those values, and a [queue family acquire operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-queue-transfers-acquire) is defined when `srcQueueFamilyIndex` is one of those values.

### Valid Usage

- If `tensor` was created with a sharing mode of [VK\_SHARING\_MODE\_CONCURRENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), `srcQueueFamilyIndex` and `dstQueueFamilyIndex` **must** both be [VK\_QUEUE\_FAMILY\_IGNORED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_IGNORED.html)
- If `tensor` was created with a sharing mode of [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), `srcQueueFamilyIndex` and `dstQueueFamilyIndex` **must** both be either [VK\_QUEUE\_FAMILY\_IGNORED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_IGNORED.html), or a valid queue family (see [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-queueprops](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-queueprops))
- If `tensor` was created with a sharing mode of [VK\_SHARING\_MODE\_EXCLUSIVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharingMode.html), and `srcQueueFamilyIndex` and `dstQueueFamilyIndex` are not [VK\_QUEUE\_FAMILY\_IGNORED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_IGNORED.html), at least one of them **must** be the same as the family of the queue that will execute this barrier
- If `tensor` is non-sparse then it **must** be bound completely and contiguously to a single [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkAccessFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2.html), [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html), [VkTensorDependencyInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDependencyInfoARM.html)
