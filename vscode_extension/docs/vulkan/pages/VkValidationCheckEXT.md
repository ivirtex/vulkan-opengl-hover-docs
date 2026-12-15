[**VkValidationCheckEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html) — Specify validation checks to disable

Possible values of elements of the [VkValidationFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html)::`pDisabledValidationChecks` array, specifying validation checks to be disabled, are:

```c
// Provided by VK_EXT_validation_flags
typedef enum VkValidationCheckEXT {
    VK_VALIDATION_CHECK_ALL_EXT = 0,
    VK_VALIDATION_CHECK_SHADERS_EXT = 1,
} VkValidationCheckEXT;
```

## Description

- [VK\_VALIDATION\_CHECK\_ALL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html) specifies that all validation checks are disabled.
- [VK\_VALIDATION\_CHECK\_SHADERS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCheckEXT.html) specifies that shader validation is disabled.

## See Also

[VK\_EXT\_validation\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_flags.html), [VkValidationFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html)
