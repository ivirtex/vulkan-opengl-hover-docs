[**VkPhysicalDevicePrivateDataBaseHandleFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePrivateDataBaseHandleFeaturesNV.html) — Structure describing private data base handle features that can be supported by an implementation

The `VkPhysicalDevicePrivateDataBaseHandleFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_private_data_base_handle
typedef struct VkPhysicalDevicePrivateDataBaseHandleFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 privateDataBaseHandle;
} VkPhysicalDevicePrivateDataBaseHandleFeaturesNV;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `privateDataBaseHandle` indicates that the implementation supports querying its base handle for any device-level object by creating a [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html) with [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html) and calling `vkGetPrivateData`.

## Description

If the `VkPhysicalDevicePrivateDataBaseHandleFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDevicePrivateDataBaseHandleFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_private\_data\_base\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_private_data_base_handle.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
