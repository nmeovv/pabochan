#pragma once

#include <chrono>
#include <cstddef>
#include <optional>

#include <userver/storages/postgres/io/chrono.hpp>
#include <userver/storages/postgres/io/date.hpp>
#include <userver/storages/postgres/result_set.hpp>

#include "model/model.hpp"

namespace pabochan {

// Reads the columns of a row from left to right.
class RowReader final {
public:
    explicit RowReader(userver::storages::postgres::Row row) : row_{std::move(row)} {}

    template <typename T>
    RowReader& operator>>(T& value) {
        row_[next_++].To(value);
        return *this;
    }

    RowReader& operator>>(Time& value) {
        value = ToTime(row_[next_++].As<userver::storages::postgres::TimePointTz>());
        return *this;
    }

    RowReader& operator>>(std::optional<Time>& value) {
        const auto time = row_[next_++].As<std::optional<userver::storages::postgres::TimePointTz>>();
        value = time ? std::optional{ToTime(*time)} : std::nullopt;
        return *this;
    }

    RowReader& operator>>(std::chrono::sys_days& value) {
        value = std::chrono::time_point_cast<std::chrono::days>(
            row_[next_++].As<userver::storages::postgres::Date>().GetSysDays()
        );
        return *this;
    }

    RowReader& Skip() {
        ++next_;
        return *this;
    }

private:
    static Time ToTime(userver::storages::postgres::TimePointTz time) {
        return std::chrono::time_point_cast<std::chrono::microseconds>(time.GetUnderlying());
    }

    userver::storages::postgres::Row row_;
    std::size_t next_{0};
};

}  // namespace pabochan
