[**VkValidationFlagsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html) — Specify validation checks to disable for a Vulkan instance

When creating a Vulkan instance for which you wish to disable validation checks, add a [VkValidationFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html) structure to the `pNext` chain of the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) structure, specifying the checks to be disabled.

```c
// Provided by VK_EXT_validation_flags
typedef struct VkValidationFlagsEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t disabledValidationCheckCount;
    const VkValidationCheckEXT* pDisabledValidationChecks;
} VkValidationFlagsEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `disabledValidationCheckCount` is the number of checks to disable.
- `pDisabledValidationChecks` is a pointer to an array of [VkValidationCheckEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html) values specifying the validation checks to be disabled.

## See Also

[VK\_EXT\_validation\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_flags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkValidationCheckEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html)
