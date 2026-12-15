[**VkPhysicalDeviceMaintenance9PropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance9PropertiesKHR.html) — Structure describing various implementation-defined properties introduced with VK_KHR_maintenance9

The `VkPhysicalDeviceMaintenance9PropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance9
typedef struct VkPhysicalDeviceMaintenance9PropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 image2DViewOf3DSparse;
    VkDefaultVertexAttributeValueKHR defaultVertexAttributeValue;
} VkPhysicalDeviceMaintenance9PropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- If the [`image2DViewOf3D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-image2DViewOf3D) feature is enabled, `image2DViewOf3DSparse` indicates whether the implementation supports binding a slice of a sparse 3D image to a 2D image view.
- `defaultVertexAttributeValue` is a [VkDefaultVertexAttributeValueKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDefaultVertexAttributeValueKHR.html) that indicates what value the implementation will return when the vertex shader reads unbound vertex attributes. Unbound attributes are those that have no corresponding [VkVertexInputAttributeDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputAttributeDescription.html)::`location` defined in the bound graphics pipeline or no corresponding [VkVertexInputAttributeDescription2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputAttributeDescription2EXT.html)::`location` set by the most recent call to [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html) when the state is dynamic .

## Description

If the `VkPhysicalDeviceMaintenance9PropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_KHR\_maintenance9](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance9.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDefaultVertexAttributeValueKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDefaultVertexAttributeValueKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
