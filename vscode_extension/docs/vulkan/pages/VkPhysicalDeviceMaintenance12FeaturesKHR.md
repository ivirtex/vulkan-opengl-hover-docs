[**VkPhysicalDeviceMaintenance12FeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance12FeaturesKHR.html) — Structure describing whether the implementation supports maintenance12 functionality

The `VkPhysicalDeviceMaintenance12FeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance12
typedef struct VkPhysicalDeviceMaintenance12FeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 maintenance12;
} VkPhysicalDeviceMaintenance12FeaturesKHR;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maintenance12` indicates that the implementation supports the following:

  - Non-uniform indexing of values within a variable with a `PushConstant` storage class.
  - Single-aspected depth/stencil blits and resolves
  - A dedicated limit for input attachment indices
  - `VkDeviceQueueCreateInfo`::`pQueuePriorities` is allowed to be `NULL`

## Description

If the `VkPhysicalDeviceMaintenance12FeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceMaintenance12FeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_maintenance12](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance12.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
