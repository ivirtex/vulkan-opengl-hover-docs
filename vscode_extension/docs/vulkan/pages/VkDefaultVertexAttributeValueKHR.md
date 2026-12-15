[**VkDefaultVertexAttributeValueKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDefaultVertexAttributeValueKHR.html) — Values returned for unbound vertex attributes

The possible values returned by the implementation when the vertex shader reads an unbound vertex attribute are:

```c
// Provided by VK_KHR_maintenance9
typedef enum VkDefaultVertexAttributeValueKHR {
    VK_DEFAULT_VERTEX_ATTRIBUTE_VALUE_ZERO_ZERO_ZERO_ZERO_KHR = 0,
    VK_DEFAULT_VERTEX_ATTRIBUTE_VALUE_ZERO_ZERO_ZERO_ONE_KHR = 1,
} VkDefaultVertexAttributeValueKHR;
```

## Description

- [VK\_DEFAULT\_VERTEX\_ATTRIBUTE\_VALUE\_ZERO\_ZERO\_ZERO\_ZERO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDefaultVertexAttributeValueKHR.html) - the value read for an unbound vertex attribute is (0,0,0,0).
- [VK\_DEFAULT\_VERTEX\_ATTRIBUTE\_VALUE\_ZERO\_ZERO\_ZERO\_ONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDefaultVertexAttributeValueKHR.html) - the value read for an unbound vertex attribute is (0,0,0,1).

## See Also

[VK\_KHR\_maintenance9](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance9.html), [VkPhysicalDeviceMaintenance9PropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance9PropertiesKHR.html)
