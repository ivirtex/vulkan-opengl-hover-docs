[**VkDeviceQueueCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) — Structure specifying parameters of a newly created device queue

The `VkDeviceQueueCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDeviceQueueCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkDeviceQueueCreateFlags flags;
    uint32_t queueFamilyIndex;
    uint32_t queueCount;
    const float* pQueuePriorities;
} VkDeviceQueueCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask indicating behavior of the queues.
- `queueFamilyIndex` is an unsigned integer indicating the index of the queue family in which to create the queues on this device. This index corresponds to the index of an element of the `pQueueFamilyProperties` array that was returned by `vkGetPhysicalDeviceQueueFamilyProperties`.
- `queueCount` is an unsigned integer specifying the number of queues to create in the queue family indicated by `queueFamilyIndex`, and with the behavior specified by `flags`.
- `pQueuePriorities` is a pointer to an array of `queueCount` normalized floating-point values, specifying priorities of work that will be submitted to each created queue. See [Queue Priority](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-priority) for more information.

## Description

Some queue families support functionality which requires a device feature or extension to be enabled, as indicated by the [VkQueueFamilyProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties.html)::`queueFlags` member. Applications **may** create such queues and submit [queue submission commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-submission) to them without enabling the corresponding feature or extension, but **must** not utilize the specific functionality that they did not enable.

For example, [sparse memory management operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sparsememory) **can** be performed on queues from queue families exposing the [VK\_QUEUE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) bit, provided the [sparseBinding](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sparseBinding) feature is enabled. If a queue family supports both the [VK\_QUEUE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) and [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) bits, applications **may** create a queue from this family and issue transfer operations without enabling the [sparseBinding](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sparseBinding) feature.

If the device is being created with the [maintenance12](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance12) feature enabled, `pQueuePriorities` **can** be set to `NULL`. When this is the case, the behavior is as if `pQueuePriorities` pointed to an array of identical queue priority values. The actual implicit priority value is implementation-defined, and no guarantees are made about the priorities of queues created in this manner relative to the priorities of any other queues belonging to the same queue family of the same physical device.

### Valid Usage

- `queueFamilyIndex` **must** be less than `pQueueFamilyPropertyCount` returned by `vkGetPhysicalDeviceQueueFamilyProperties`
- `queueCount` **must** be less than or equal to the `queueCount` member of the `VkQueueFamilyProperties` structure, as returned by `vkGetPhysicalDeviceQueueFamilyProperties` in the `pQueueFamilyProperties`\[queueFamilyIndex]
- If the [`maintenance12`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance12) feature is not enabled on the device being created, `pQueuePriorities` **must** not be `NULL`
- If `pQueuePriorities` is not `NULL`, each element of `pQueuePriorities` **must** be between `0.0` and `1.0` inclusive
- If the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) feature is not enabled, the [VK\_DEVICE\_QUEUE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html) bit of `flags` **must** not be set
- If `flags` includes [VK\_DEVICE\_QUEUE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html), `queueFamilyIndex` **must** be the index of a queue family that includes the [VK\_QUEUE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) capability
- If the `pNext` chain includes a [VkDeviceQueueShaderCoreControlCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueShaderCoreControlCreateInfoARM.html) structure then [VkPhysicalDeviceSchedulingControlsPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsPropertiesARM.html)::`schedulingControlsFlags` **must** contain [VK\_PHYSICAL\_DEVICE\_SCHEDULING\_CONTROLS\_SHADER\_CORE\_COUNT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagBitsARM.html)
- If the [`internallySynchronizedQueues`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-internallySynchronizedQueues) feature is not enabled, `flags` **must** not include [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html), [VkDeviceQueueCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
