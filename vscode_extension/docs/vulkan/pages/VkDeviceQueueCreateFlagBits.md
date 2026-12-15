[**VkDeviceQueueCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html) — Bitmask specifying behavior of the queue

Bits which **can** be set in [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html)::`flags`, specifying usage behavior of a queue, are:

```c
// Provided by VK_VERSION_1_1
typedef enum VkDeviceQueueCreateFlagBits {
  // Provided by VK_VERSION_1_1
    VK_DEVICE_QUEUE_CREATE_PROTECTED_BIT = 0x00000001,
  // Provided by VK_KHR_internally_synchronized_queues
    VK_DEVICE_QUEUE_CREATE_INTERNALLY_SYNCHRONIZED_BIT_KHR = 0x00000004,
} VkDeviceQueueCreateFlagBits;
```

## Description

- [VK\_DEVICE\_QUEUE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html) specifies that the device queue is a protected-capable queue.
- [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html) specifies that the device queue is internally synchronized and does not require external synchronization.

## See Also

[VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkDeviceQueueCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlags.html)
