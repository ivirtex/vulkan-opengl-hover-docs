[**VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM.html) — Structure describing elapsed timer query features that can be supported by an implementation

The `VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_elapsed_timer_query
typedef struct VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM {
    VkStructureType sType;
    void* pNext;
    VkBool32 elapsedTimerQuery;
} VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `elapsedTimerQuery` indicates that the implementation supports [VK\_QUERY\_TYPE\_TIME\_ELAPSED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) queries.

## Description

If the `VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_QCOM\_elapsed\_timer\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_elapsed_timer_query.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
