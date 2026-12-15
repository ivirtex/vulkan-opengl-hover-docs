[**VkDeviceQueueShaderCoreControlCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueShaderCoreControlCreateInfoARM.html) — Control the number of shader cores used by queues

The number of shader cores used by a queue **can** be controlled by adding a `VkDeviceQueueShaderCoreControlCreateInfoARM` structure to the `pNext` chain of [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) structures.

The `VkDeviceQueueShaderCoreControlCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_scheduling_controls
typedef struct VkDeviceQueueShaderCoreControlCreateInfoARM {
    VkStructureType sType;
    void* pNext;
    uint32_t shaderCoreCount;
} VkDeviceQueueShaderCoreControlCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `shaderCoreCount` is the number of shader cores this queue uses.

## Description

Queues created without specifying `VkDeviceQueueShaderCoreControlCreateInfoARM` will default to using all the shader cores available.

### Valid Usage

- `shaderCoreCount` **must** be greater than 0 and less than or equal to the total number of shader cores as reported via [VkPhysicalDeviceShaderCoreBuiltinsPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderCoreBuiltinsPropertiesARM.html)::`shaderCoreCount`

## See Also

[VK\_ARM\_scheduling\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_scheduling_controls.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
