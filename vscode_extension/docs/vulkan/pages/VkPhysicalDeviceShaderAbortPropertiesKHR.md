[**VkPhysicalDeviceShaderAbortPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderAbortPropertiesKHR.html) — Structure describing the maximum size of a shader abort message

The `VkPhysicalDeviceShaderAbortPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_shader_abort
typedef struct VkPhysicalDeviceShaderAbortPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    uint64_t maxShaderAbortMessageSize;
} VkPhysicalDeviceShaderAbortPropertiesKHR;
```

## Members

The `VkPhysicalDeviceShaderAbortPropertiesKHR` structure describes the following:

## Description

- `maxShaderAbortMessageSize` is the maximum size in bytes of a single shader abort message that **can** be reported by `OpAbortKHR`. The size of a message is 8 bytes for the size value, plus the size of the payload as described in [VkDeviceFaultShaderAbortMessageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultShaderAbortMessageInfoKHR.html), not including any padding after the payload.

If the `VkPhysicalDeviceShaderAbortPropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_KHR\_shader\_abort](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_abort.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
