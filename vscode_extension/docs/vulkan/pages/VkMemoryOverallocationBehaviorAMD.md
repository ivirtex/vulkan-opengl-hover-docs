[**VkMemoryOverallocationBehaviorAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryOverallocationBehaviorAMD.html) — Specify memory overallocation behavior

Possible values for [VkDeviceMemoryOverallocationCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryOverallocationCreateInfoAMD.html)::`overallocationBehavior` include:

```c
// Provided by VK_AMD_memory_overallocation_behavior
typedef enum VkMemoryOverallocationBehaviorAMD {
    VK_MEMORY_OVERALLOCATION_BEHAVIOR_DEFAULT_AMD = 0,
    VK_MEMORY_OVERALLOCATION_BEHAVIOR_ALLOWED_AMD = 1,
    VK_MEMORY_OVERALLOCATION_BEHAVIOR_DISALLOWED_AMD = 2,
} VkMemoryOverallocationBehaviorAMD;
```

## Description

- [VK\_MEMORY\_OVERALLOCATION\_BEHAVIOR\_DEFAULT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryOverallocationBehaviorAMD.html) lets the implementation decide if overallocation is allowed.
- [VK\_MEMORY\_OVERALLOCATION\_BEHAVIOR\_ALLOWED\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryOverallocationBehaviorAMD.html) specifies overallocation is allowed if platform permits.
- [VK\_MEMORY\_OVERALLOCATION\_BEHAVIOR\_DISALLOWED\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryOverallocationBehaviorAMD.html) specifies the application is not allowed to allocate device memory beyond the heap sizes reported by [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html). Allocations that are not explicitly made by the application within the scope of the Vulkan instance are not accounted for.

## See Also

[VK\_AMD\_memory\_overallocation\_behavior](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_memory_overallocation_behavior.html), [VkDeviceMemoryOverallocationCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryOverallocationCreateInfoAMD.html)
