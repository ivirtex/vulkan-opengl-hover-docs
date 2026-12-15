[**VkQueueFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) — Bitmask specifying capabilities of queues in a queue family

Bits which **may** be set in [VkQueueFamilyProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties.html)::`queueFlags`, indicating capabilities of queues in a queue family are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkQueueFlagBits {
    VK_QUEUE_GRAPHICS_BIT = 0x00000001,
    VK_QUEUE_COMPUTE_BIT = 0x00000002,
    VK_QUEUE_TRANSFER_BIT = 0x00000004,
    VK_QUEUE_SPARSE_BINDING_BIT = 0x00000008,
  // Provided by VK_VERSION_1_1
    VK_QUEUE_PROTECTED_BIT = 0x00000010,
  // Provided by VK_KHR_video_decode_queue
    VK_QUEUE_VIDEO_DECODE_BIT_KHR = 0x00000020,
  // Provided by VK_KHR_video_encode_queue
    VK_QUEUE_VIDEO_ENCODE_BIT_KHR = 0x00000040,
  // Provided by VK_NV_optical_flow
    VK_QUEUE_OPTICAL_FLOW_BIT_NV = 0x00000100,
  // Provided by VK_ARM_data_graph
    VK_QUEUE_DATA_GRAPH_BIT_ARM = 0x00000400,
} VkQueueFlagBits;
```

## Description

- [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support graphics operations.
- [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support compute operations.
- [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support transfer operations.
- [VK\_QUEUE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support sparse memory management operations (see [Sparse Resources](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sparsememory)). If any of the sparse resource features are supported, then at least one queue family **must** support this bit.
- [VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support [video decode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations).
- [VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support [video encode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_QUEUE\_OPTICAL\_FLOW\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support optical flow operations.
- [VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support [data graph operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphs-operations).
- [VK\_QUEUE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) specifies that queues in this queue family support the [VK\_DEVICE\_QUEUE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html) bit (see [Protected Memory](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-protected-memory)). If the physical device supports the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) feature, at least one of its queue families **must** support this bit.

At least one queue family of at least one physical device exposed by the implementation **must** support at least one of the following sets of operations:

- graphics operations
- compute operations
- video encode operations
- video decode operations

If an implementation exposes any queue family that supports graphics operations, at least one queue family of at least one physical device exposed by the implementation **must** support both graphics and compute operations.

Furthermore, if the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) physical device feature is supported, then at least one queue family of at least one physical device exposed by the implementation **must** support graphics operations, compute operations, and protected memory operations.

> All commands that are allowed on a queue that supports transfer operations are also allowed on a queue that supports either graphics or compute operations. Thus, if the capabilities of a queue family include [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html), then reporting the [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capability separately for that queue family is **optional**.

For further details see [Queues](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-queues).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkQueueFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlags.html)
