[**VkValidationFeatureDisableEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) — Specify validation features to disable

Possible values of elements of the [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html)::`pDisabledValidationFeatures` array, specifying validation features to be disabled, are:

```c
// Provided by VK_EXT_validation_features
typedef enum VkValidationFeatureDisableEXT {
    VK_VALIDATION_FEATURE_DISABLE_ALL_EXT = 0,
    VK_VALIDATION_FEATURE_DISABLE_SHADERS_EXT = 1,
    VK_VALIDATION_FEATURE_DISABLE_THREAD_SAFETY_EXT = 2,
    VK_VALIDATION_FEATURE_DISABLE_API_PARAMETERS_EXT = 3,
    VK_VALIDATION_FEATURE_DISABLE_OBJECT_LIFETIMES_EXT = 4,
    VK_VALIDATION_FEATURE_DISABLE_CORE_CHECKS_EXT = 5,
    VK_VALIDATION_FEATURE_DISABLE_UNIQUE_HANDLES_EXT = 6,
    VK_VALIDATION_FEATURE_DISABLE_SHADER_VALIDATION_CACHE_EXT = 7,
} VkValidationFeatureDisableEXT;
```

## Description

- [VK\_VALIDATION\_FEATURE\_DISABLE\_ALL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that all validation checks are disabled.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_SHADERS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that shader validation, both runtime and standalone, is disabled. This validation occurs inside [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html) and [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html). This feature is enabled by default.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_THREAD\_SAFETY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that thread safety validation is disabled. This feature is enabled by default.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_API\_PARAMETERS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that stateless parameter validation is disabled. This feature is enabled by default.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_OBJECT\_LIFETIMES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that object lifetime validation is disabled. This feature is enabled by default.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_CORE\_CHECKS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that core validation checks are disabled. This feature is enabled by default. If this feature is disabled, [VK\_VALIDATION\_FEATURE\_DISABLE\_SHADERS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) is implied.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_UNIQUE\_HANDLES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that protection against duplicate non-dispatchable object handles is disabled. This feature is enabled by default.
- [VK\_VALIDATION\_FEATURE\_DISABLE\_SHADER\_VALIDATION\_CACHE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeatureDisableEXT.html) specifies that there will be no caching of shader validation results and every shader will be validated on every application execution. Shader validation caching is enabled by default.

## See Also

[VK\_EXT\_validation\_features](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_features.html), [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html)
