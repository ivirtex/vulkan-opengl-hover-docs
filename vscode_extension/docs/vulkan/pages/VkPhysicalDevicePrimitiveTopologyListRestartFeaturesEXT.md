[**VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT.html) — Structure describing whether list type primitives can support primitive restart

The `VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_primitive_topology_list_restart
typedef struct VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 primitiveTopologyListRestart;
    VkBool32 primitiveTopologyPatchListRestart;
} VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `primitiveTopologyListRestart` indicates that list type primitives, [VK\_PRIMITIVE\_TOPOLOGY\_POINT\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_LINE\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_TRIANGLE\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), [VK\_PRIMITIVE\_TOPOLOGY\_LINE\_LIST\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html) and [VK\_PRIMITIVE\_TOPOLOGY\_TRIANGLE\_LIST\_WITH\_ADJACENCY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html), **can** use the primitive restart index value in index buffers.
- `primitiveTopologyPatchListRestart` indicates that the [VK\_PRIMITIVE\_TOPOLOGY\_PATCH\_LIST](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrimitiveTopology.html) topology **can** use the primitive restart index value in index buffers.

## Description

If the `VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDevicePrimitiveTopologyListRestartFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_primitive\_topology\_list\_restart](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_primitive_topology_list_restart.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
