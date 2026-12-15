[**VkValidationFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html) — Specify validation features to enable or disable for a Vulkan instance

When creating a Vulkan instance for which you wish to enable or disable specific validation features, add a [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html) structure to the `pNext` chain of the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) structure, specifying the features to be enabled or disabled.

```c
// Provided by VK_EXT_validation_features
typedef struct VkValidationFeaturesEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t enabledValidationFeatureCount;
    const VkValidationFeatureEnableEXT* pEnabledValidationFeatures;
    uint32_t disabledValidationFeatureCount;
    const VkValidationFeatureDisableEXT* pDisabledValidationFeatures;
} VkValidationFeaturesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `enabledValidationFeatureCount` is the number of features to enable.
- `pEnabledValidationFeatures` is a pointer to an array of [VkValidationFeatureEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html) values specifying the validation features to be enabled.
- `disabledValidationFeatureCount` is the number of features to disable.
- `pDisabledValidationFeatures` is a pointer to an array of [VkValidationFeatureDisableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) values specifying the validation features to be disabled.

### Valid Usage

- If the `pEnabledValidationFeatures` array contains [VK\_VALIDATION\_FEATURE\_ENABLE\_GPU\_ASSISTED\_RESERVE\_BINDING\_SLOT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html), then it **must** also contain [VK\_VALIDATION\_FEATURE\_ENABLE\_GPU\_ASSISTED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html) or [VK\_VALIDATION\_FEATURE\_ENABLE\_DEBUG\_PRINTF\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html)

## See Also

[VK\_EXT\_validation\_features](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_features.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkValidationFeatureDisableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html), [VkValidationFeatureEnableEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureEnableEXT.html)
