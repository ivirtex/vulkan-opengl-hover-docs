[**VkPhysicalDeviceApplicationDriverStateFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceApplicationDriverStateFeaturesNV.html) — Structure indicating support for application driver state capture and restore

The `VkPhysicalDeviceApplicationDriverStateFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_application_driver_state
typedef struct VkPhysicalDeviceApplicationDriverStateFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 applicationDriverState;
} VkPhysicalDeviceApplicationDriverStateFeaturesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `applicationDriverState` indicates whether the implementation supports application driver state capture and restore.

## Description

If the `VkPhysicalDeviceApplicationDriverStateFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceApplicationDriverStateFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_application\_driver\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_application_driver_state.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
